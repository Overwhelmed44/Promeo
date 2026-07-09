package targets

type target map[string]map[string]string
type promTarget struct {
	Hosts  []string          `json:"hosts"`
	Labels map[string]string `json:"labels"`
}
type storeTargets target

type TargetManager struct {
	targets storeTargets
}

func NewTargetManager() *TargetManager {
	return &TargetManager{
		targets: make(storeTargets),
	}
}

func (tm *TargetManager) AddTarget(host string, labels map[string]string) bool {
	_, ex := tm.targets[host]

	if !ex {
		tm.targets[host] = labels
	}

	return ex
}

func (tm *TargetManager) RemoveTarget(host string) {
	delete(tm.targets, host)
}

func (tm *TargetManager) GetTargets() []promTarget {
	pt := []promTarget{}

	for targetHost, labels := range tm.targets {
		pt = append(pt, promTarget{
			Hosts:  []string{targetHost},
			Labels: labels,
		})
	}

	return pt
}
