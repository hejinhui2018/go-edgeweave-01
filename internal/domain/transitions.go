package domain

import "fmt"

func CanReleaseTransition(from, to ReleaseStatus) bool {
	switch from {
	case ReleaseDraft:
		return to == ReleaseQueued
	case ReleaseQueued:
		return to == ReleaseRunning || to == ReleasePaused
	case ReleaseRunning:
		return to == ReleasePaused || to == ReleaseBlocked || to == ReleaseSucceeded || to == ReleaseRollingBack || to == ReleaseFailed
	case ReleasePaused:
		return to == ReleaseRunning || to == ReleaseRollingBack
	case ReleaseBlocked:
		return to == ReleaseRunning || to == ReleaseRollingBack || to == ReleaseFailed
	case ReleaseRollingBack:
		return to == ReleaseRolledBack || to == ReleaseFailed
	default:
		return false
	}
}

func CanWaveTransition(from, to WaveStatus) bool {
	switch from {
	case WavePending:
		return to == WaveReady || to == WaveBlocked
	case WaveReady:
		return to == WaveRunning || to == WaveBlocked
	case WaveRunning:
		return to == WaveSucceeded || to == WaveBlocked || to == WaveRolledBack
	case WaveBlocked:
		return to == WaveReady || to == WaveRolledBack
	default:
		return false
	}
}

func CanNodeTransition(from, to NodeStatus) bool {
	switch from {
	case NodePending:
		return to == NodeDeploying || to == NodeSkipped
	case NodeDeploying:
		return to == NodeVerifying || to == NodeFailed || to == NodeRollingBack
	case NodeVerifying:
		return to == NodeSucceeded || to == NodeFailed
	case NodeFailed:
		return to == NodePending || to == NodeRollingBack || to == NodeSkipped
	case NodeSucceeded:
		return to == NodeRollingBack
	case NodeRollingBack:
		return to == NodeRolledBack || to == NodeFailed
	default:
		return false
	}
}

func TransitionRelease(r *Release, to ReleaseStatus) error {
	if !CanReleaseTransition(r.Status, to) {
		return fmt.Errorf("%w: release %s -> %s", ErrConflict, r.Status, to)
	}
	r.Status = to
	return nil
}

func TransitionWave(w *Wave, to WaveStatus) error {
	if !CanWaveTransition(w.Status, to) {
		return fmt.Errorf("%w: wave %s -> %s", ErrConflict, w.Status, to)
	}
	w.Status = to
	return nil
}

func TransitionNode(n *Node, to NodeStatus) error {
	if !CanNodeTransition(n.Status, to) {
		return fmt.Errorf("%w: node %s -> %s", ErrConflict, n.Status, to)
	}
	n.Status = to
	return nil
}
