package targets

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type promTarget struct {
	Targets []string          `json:"targets"`
	Labels  map[string]string `json:"labels"`
}
type storeTargets map[string]promTarget

type TargetManager struct {
	targets  storeTargets
	savePath string
}

func (tm *TargetManager) load() {
	data, err := os.ReadFile(tm.savePath)

	if err != nil {
		if !os.IsNotExist(err) {
			log.Println("An error occurred trying to load targets")
		}

		return
	}

	st := make(storeTargets)
	if err := json.Unmarshal(data, &st); err == nil {
		log.Println("Targets loaded")

		tm.targets = st
	}
}

func (tm *TargetManager) dump() error {
	b, err := json.Marshal(tm.targets)

	if err != nil {
		return err
	}

	return os.WriteFile(tm.savePath, b, 0644)
}

func NewTargetManager() *TargetManager {
	savePath := "/promeo/targets.json"

	ntm := &TargetManager{
		targets:  make(storeTargets),
		savePath: savePath,
	}
	ntm.load()

	return ntm
}

func (tm *TargetManager) AddTarget(host string, ports []uint, labels map[string]string) bool {
	_, ex := tm.targets[host]
	hosts := []string{}

	for _, port := range ports {
		hosts = append(hosts, fmt.Sprintf("%s:%d", host, port))
	}

	tm.targets[host] = promTarget{
		Targets: hosts,
		Labels:  labels,
	}
	tm.dump()

	return ex
}

func (tm *TargetManager) RemoveTarget(host string) {
	delete(tm.targets, host)
	tm.dump()
}

func (tm *TargetManager) GetTargets() []promTarget {
	pt := []promTarget{}

	for _, targetData := range tm.targets {
		pt = append(pt, promTarget{
			Targets: targetData.Targets,
			Labels:  targetData.Labels,
		})
	}

	return pt
}
