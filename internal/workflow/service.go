package workflow

import (
	"context"
	"fmt"
	"sync"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/events"
	"edgeweave/internal/storage"
)

type Service struct {
	mu          sync.RWMutex
	releases    map[string]*domain.Release
	journal     *events.Journal
	store       *storage.Store
	checkpoints *storage.Checkpoints
	index       *storage.ReleaseIndex
	executor    Executor
	now         func() time.Time
	idCounter   uint64
}

func NewService(store *storage.Store, executor Executor) (*Service, error) {
	if store == nil {
		return nil, fmt.Errorf("store is required")
	}
	if executor == nil {
		executor = Simulator{}
	}
	snapshot, journal, err := (storage.Recovery{Store: store}).Restore()
	if err != nil {
		return nil, err
	}
	s := &Service{releases: snapshot.Releases, journal: journal, store: store, checkpoints: storage.NewCheckpoints(), index: storage.NewReleaseIndex(), executor: executor, now: time.Now}
	s.index.Rebuild(s.releases)
	return s, nil
}

func (s *Service) nextID(prefix string) string {
	s.idCounter++
	return fmt.Sprintf("%s-%s-%04d", prefix, s.now().UTC().Format("20060102"), s.idCounter)
}

func (s *Service) Create(plan domain.ReleasePlan, actor, key string) (domain.ReleaseSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key != "" {
		for _, release := range s.releases {
			if _, ok := release.Idempotency[key]; ok {
				return domain.Summarize(release), nil
			}
		}
	}
	release, err := BuildRelease(s.nextID("rel"), plan, s.now().UTC())
	if err != nil {
		return domain.ReleaseSummary{}, err
	}
	if key != "" {
		release.Idempotency[key] = release.ID
	}
	s.releases[release.ID] = release
	s.index.Add(release)
	s.emit(release, events.ReleaseCreated, actor, "创建发布", map[string]any{"application": plan.Application, "version": plan.Version})
	if err := s.persistLocked(); err != nil {
		delete(s.releases, release.ID)
		return domain.ReleaseSummary{}, err
	}
	return domain.Summarize(release), nil
}

func (s *Service) Get(id string) (domain.Release, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.releases[id]
	if !ok {
		return domain.Release{}, domain.ErrNotFound
	}
	return cloneRelease(*r), nil
}

func (s *Service) List(application string) []domain.ReleaseSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.ReleaseSummary, 0)
	for _, r := range s.releases {
		if application == "" || application == r.Application {
			out = append(out, domain.Summarize(r))
		}
	}
	return out
}

func (s *Service) Events(id string, since uint64) ([]events.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.releases[id]; !ok {
		return nil, domain.ErrNotFound
	}
	all := s.journal.Since(since)
	out := all[:0]
	for _, event := range all {
		if event.ReleaseID == id {
			out = append(out, event)
		}
	}
	return out, nil
}

// NeedsAdvance reports whether the scheduler should continue a running release.
func (s *Service) NeedsAdvance(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	release, ok := s.releases[id]
	if !ok || release.Status != domain.ReleaseRunning {
		return false
	}
	for _, wave := range release.Waves {
		if wave.Status == domain.WavePending {
			return true
		}
	}
	return false
}

func (s *Service) Apply(ctx context.Context, cmd domain.Command) (domain.ReleaseSummary, error) {
	if !cmd.IsValid() {
		return domain.ReleaseSummary{}, domain.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	release, ok := s.releases[cmd.ReleaseID]
	if !ok {
		return domain.ReleaseSummary{}, domain.ErrNotFound
	}
	if previous, exists := release.Idempotency[cmd.ID]; exists {
		if previous == cmd.Kind {
			return domain.Summarize(release), domain.ErrAlreadyApplied
		}
		return domain.ReleaseSummary{}, fmt.Errorf("%w: command id reused", domain.ErrConflict)
	}
	if cmd.At.IsZero() {
		cmd.At = s.now().UTC()
	}
	var err error
	switch cmd.Kind {
	case domain.CommandQueue:
		err = s.queueLocked(release, cmd)
	case domain.CommandStart, domain.CommandAdvance:
		err = s.advanceLocked(ctx, release, cmd)
	case domain.CommandPause:
		err = s.pauseLocked(release, cmd)
	case domain.CommandResume:
		err = s.resumeLocked(release, cmd)
	case domain.CommandRetryNode:
		err = s.retryLocked(release, cmd)
	case domain.CommandSkipNode:
		err = s.skipLocked(release, cmd)
	case domain.CommandRollback:
		err = s.rollbackLocked(ctx, release, cmd)
	default:
		err = fmt.Errorf("%w: unknown command %s", domain.ErrInvalid, cmd.Kind)
	}
	if err != nil {
		return domain.ReleaseSummary{}, err
	}
	release.Idempotency[cmd.ID] = cmd.Kind
	release.Revision++
	release.UpdatedAt = cmd.At
	if err := s.persistLocked(); err != nil {
		return domain.ReleaseSummary{}, err
	}
	return domain.Summarize(release), nil
}

func (s *Service) queueLocked(r *domain.Release, cmd domain.Command) error {
	if err := domain.TransitionRelease(r, domain.ReleaseQueued); err != nil {
		return err
	}
	if len(r.Waves) > 0 {
		if err := domain.TransitionWave(&r.Waves[0], domain.WaveReady); err != nil {
			return err
		}
	}
	s.emit(r, events.ReleaseQueued, cmd.Actor, "发布已排队", nil)
	s.emit(r, events.WaveReady, cmd.Actor, "首个波次已就绪", map[string]any{"wave_id": r.Waves[0].ID})
	return nil
}

func (s *Service) advanceLocked(ctx context.Context, r *domain.Release, cmd domain.Command) error {
	if r.Status == domain.ReleasePaused {
		return domain.ErrPaused
	}
	if r.Status == domain.ReleaseQueued {
		if err := domain.TransitionRelease(r, domain.ReleaseRunning); err != nil {
			return err
		}
		s.emit(r, events.ReleaseStarted, cmd.Actor, "发布开始执行", nil)
	}
	if r.Status != domain.ReleaseRunning {
		return fmt.Errorf("%w: cannot advance from %s", domain.ErrConflict, r.Status)
	}
	wave := nextReadyWave(r)
	if wave == nil {
		if allWavesSucceeded(r) {
			_ = domain.TransitionRelease(r, domain.ReleaseSucceeded)
			s.emit(r, events.ReleaseDone, cmd.Actor, "发布完成", nil)
			return nil
		}
		return domain.ErrNoWork
	}
	if err := domain.TransitionWave(wave, domain.WaveRunning); err != nil {
		return err
	}
	now := s.now().UTC()
	wave.StartedAt = &now
	s.emit(r, events.WaveStarted, cmd.Actor, "波次开始执行", map[string]any{"wave_id": wave.ID})
	for i := range wave.Nodes {
		node := &wave.Nodes[i]
		if node.Status == domain.NodeSkipped || node.Status == domain.NodeSucceeded {
			continue
		}
		if err := domain.TransitionNode(node, domain.NodeDeploying); err != nil {
			return err
		}
		node.Attempts++
		node.UpdatedAt = now
		deployed := s.executor.Deploy(ctx, *r, *wave, *node)
		if !deployed.Healthy {
			_ = domain.TransitionNode(node, domain.NodeFailed)
			node.LastMessage = deployed.Message
			r.LastError = deployed.Message
			_ = domain.TransitionWave(wave, domain.WaveBlocked)
			_ = domain.TransitionRelease(r, domain.ReleaseBlocked)
			s.emit(r, events.NodeFailed, cmd.Actor, deployed.Message, map[string]any{"node_id": node.ID, "attempt": node.Attempts})
			s.emit(r, events.ReleaseBlocked, cmd.Actor, "波次被阻塞", map[string]any{"wave_id": wave.ID})
			return nil
		}
		_ = domain.TransitionNode(node, domain.NodeVerifying)
		verified := s.executor.Verify(ctx, *r, *wave, *node)
		if !verified.Healthy {
			_ = domain.TransitionNode(node, domain.NodeFailed)
			node.LastMessage = verified.Message
			r.LastError = verified.Message
			_ = domain.TransitionWave(wave, domain.WaveBlocked)
			_ = domain.TransitionRelease(r, domain.ReleaseBlocked)
			s.emit(r, events.NodeFailed, cmd.Actor, verified.Message, map[string]any{"node_id": node.ID, "attempt": node.Attempts})
			return nil
		}
		_ = domain.TransitionNode(node, domain.NodeSucceeded)
		node.LastMessage = verified.Message
		node.UpdatedAt = now
		s.emit(r, events.NodeVerified, cmd.Actor, verified.Message, map[string]any{"node_id": node.ID, "attempt": node.Attempts})
	}
	if err := domain.TransitionWave(wave, domain.WaveSucceeded); err != nil {
		return err
	}
	wave.EndedAt = &now
	s.emit(r, events.WaveDone, cmd.Actor, "波次完成", map[string]any{"wave_id": wave.ID})
	markNextWaveReady(r)
	if allWavesSucceeded(r) {
		_ = domain.TransitionRelease(r, domain.ReleaseSucceeded)
		s.emit(r, events.ReleaseDone, cmd.Actor, "发布完成", nil)
	}
	return nil
}

func (s *Service) pauseLocked(r *domain.Release, cmd domain.Command) error {
	if err := domain.TransitionRelease(r, domain.ReleasePaused); err != nil {
		return err
	}
	s.emit(r, events.ReleasePaused, cmd.Actor, "发布已暂停", map[string]any{"reason": cmd.Reason})
	return nil
}

func (s *Service) resumeLocked(r *domain.Release, cmd domain.Command) error {
	if r.Status == domain.ReleaseBlocked {
		return domain.ErrBlocked
	}
	if err := domain.TransitionRelease(r, domain.ReleaseRunning); err != nil {
		return err
	}
	s.emit(r, events.ReleaseResumed, cmd.Actor, "发布已继续", nil)
	return nil
}

func (s *Service) retryLocked(r *domain.Release, cmd domain.Command) error {
	w, ok := r.FindWave(cmd.WaveID)
	if !ok {
		return domain.ErrNotFound
	}
	n, ok := w.FindNode(cmd.NodeID)
	if !ok {
		return domain.ErrNotFound
	}
	if n.Status != domain.NodeFailed {
		return fmt.Errorf("%w: node is %s", domain.ErrConflict, n.Status)
	}
	_ = domain.TransitionNode(n, domain.NodePending)
	n.LastMessage = ""
	r.LastError = ""
	if w.Status == domain.WaveBlocked {
		_ = domain.TransitionWave(w, domain.WaveReady)
	}
	if r.Status == domain.ReleaseBlocked {
		_ = domain.TransitionRelease(r, domain.ReleaseRunning)
	}
	s.emit(r, events.NodeRetried, cmd.Actor, "失败节点已重试", map[string]any{"node_id": n.ID})
	return nil
}

func (s *Service) skipLocked(r *domain.Release, cmd domain.Command) error {
	w, ok := r.FindWave(cmd.WaveID)
	if !ok {
		return domain.ErrNotFound
	}
	n, ok := w.FindNode(cmd.NodeID)
	if !ok {
		return domain.ErrNotFound
	}
	if !n.Optional || (n.Status != domain.NodePending && n.Status != domain.NodeFailed) {
		return fmt.Errorf("%w: node cannot be skipped", domain.ErrConflict)
	}
	_ = domain.TransitionNode(n, domain.NodeSkipped)
	s.emit(r, events.NodeSkipped, cmd.Actor, "可选节点已跳过", map[string]any{"node_id": n.ID})
	return nil
}

func (s *Service) rollbackLocked(ctx context.Context, r *domain.Release, cmd domain.Command) error {
	if r.Status == domain.ReleaseSucceeded || r.Status == domain.ReleaseRunning || r.Status == domain.ReleasePaused {
		if err := domain.TransitionRelease(r, domain.ReleaseRollingBack); err != nil {
			return err
		}
	}
	if r.Status != domain.ReleaseRollingBack {
		return fmt.Errorf("%w: cannot rollback from %s", domain.ErrConflict, r.Status)
	}
	s.emit(r, events.ReleaseRollback, cmd.Actor, "开始回滚", nil)
	for wi := len(r.Waves) - 1; wi >= 0; wi-- {
		w := &r.Waves[wi]
		for ni := len(w.Nodes) - 1; ni >= 0; ni-- {
			n := &w.Nodes[ni]
			if n.Status != domain.NodeSucceeded {
				continue
			}
			_ = domain.TransitionNode(n, domain.NodeRollingBack)
			result := s.executor.Rollback(ctx, *r, *w, *n)
			if !result.Healthy {
				n.LastMessage = result.Message
				_ = domain.TransitionNode(n, domain.NodeFailed)
				_ = domain.TransitionRelease(r, domain.ReleaseFailed)
				return nil
			}
			_ = domain.TransitionNode(n, domain.NodeRolledBack)
		}
		if w.Status == domain.WaveSucceeded {
			_ = domain.TransitionWave(w, domain.WaveRolledBack)
		}
	}
	_ = domain.TransitionRelease(r, domain.ReleaseRolledBack)
	return nil
}

func (s *Service) emit(r *domain.Release, kind, actor, message string, data map[string]any) {
	event := s.journal.Append(events.Event{ID: s.nextID("evt"), Kind: kind, ReleaseID: r.ID, Actor: actor, Message: message, Data: data, At: s.now().UTC()})
	r.Events = append(r.Events, domain.EventRef{Sequence: event.Sequence, Kind: event.Kind, At: event.At})
}

func (s *Service) persistLocked() error {
	return (&storage.Recovery{Store: s.store}).Checkpoint(domain.Snapshot{Releases: s.releases}, s.journal)
}

func cloneRelease(r domain.Release) domain.Release {
	out := r
	out.Waves = append([]domain.Wave(nil), r.Waves...)
	for i := range out.Waves {
		out.Waves[i].Nodes = append([]domain.Node(nil), r.Waves[i].Nodes...)
	}
	out.Events = append([]domain.EventRef(nil), r.Events...)
	out.Idempotency = make(map[string]string, len(r.Idempotency))
	for k, v := range r.Idempotency {
		out.Idempotency[k] = v
	}
	return out
}

func nextReadyWave(r *domain.Release) *domain.Wave {
	for i := range r.Waves {
		if r.Waves[i].Status == domain.WaveReady {
			return &r.Waves[i]
		}
	}
	return nil
}

func markNextWaveReady(r *domain.Release) {
	for i := range r.Waves {
		if r.Waves[i].Status == domain.WavePending {
			_ = domain.TransitionWave(&r.Waves[i], domain.WaveReady)
			return
		}
	}
}

func allWavesSucceeded(r *domain.Release) bool {
	for _, w := range r.Waves {
		if w.Status != domain.WaveSucceeded {
			return false
		}
	}
	return true
}
