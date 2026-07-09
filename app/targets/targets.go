package targets

import (
	"encoding/json"
	"log"
	"os"
)

type target map[string]map[string]string
type promTarget struct {
	Hosts  []string          `json:"hosts"`
	Labels map[string]string `json:"labels"`
}
type storeTargets target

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

func (tm *TargetManager) AddTarget(host string, labels map[string]string) bool {
	_, ex := tm.targets[host]

	if !ex {
		tm.targets[host] = labels
		tm.dump()
	}

	return ex
}

func (tm *TargetManager) RemoveTarget(host string) {
	delete(tm.targets, host)
	tm.dump()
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
