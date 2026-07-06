package targets

type target map[string]map[string]string
type promTarget struct {
	Hosts  []string          `json:"hosts"`
	Labels map[string]string `json:"labels"`
}
type storeTargets target

var targets storeTargets = make(storeTargets)

func AddTarget(host string, labels map[string]string) bool {
	_, ex := targets[host]

	if !ex {
		targets[host] = labels
	}

	return ex
}

func RemoveTarget(host string) {
	delete(targets, host)
}

func GetTargets() []promTarget {
	pt := []promTarget{}

	for targetHost, labels := range targets {
		pt = append(pt, promTarget{
			Hosts:  []string{targetHost},
			Labels: labels,
		})
	}

	return pt
}
