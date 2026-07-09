package targets

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type promTarget struct {
	Targets []string          `json:"targets"`
	Labels  map[string]string `json:"labels"`
}
type storeTarget struct {
	promTarget
	LastRefreshed int64
}
type storeTargets map[string]storeTarget

type TargetManager struct {
	targets      storeTargets
	savePath     string
	expiresAfter int64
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

func NewTargetManager(expiresAfter string) *TargetManager {
	savePath := "/promeo/targets.json"
	ea, err := strconv.Atoi(expiresAfter)
	if err != nil {
		ea = 86400
	}

	ntm := &TargetManager{
		targets:      make(storeTargets),
		savePath:     savePath,
		expiresAfter: int64(ea),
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

	tm.targets[host] = storeTarget{
		promTarget: promTarget{
			Targets: hosts,
			Labels:  labels,
		},
		LastRefreshed: time.Now().UTC().Unix(),
	}
	tm.dump()

	return ex
}

func (tm *TargetManager) RemoveTargets(hosts []string) {
	for _, host := range hosts {
		delete(tm.targets, host)
	}
	tm.dump()
}

func (tm *TargetManager) GetTargets() []promTarget {
	pt := []promTarget{}
	expired := []string{}

	for host, targetData := range tm.targets {
		if targetData.LastRefreshed+tm.expiresAfter < time.Now().UTC().Unix() {
			log.Printf("Host %s expired\n", host)
			expired = append(expired, host)

			continue
		}

		pt = append(pt, promTarget{
			Targets: targetData.Targets,
			Labels:  targetData.Labels,
		})
	}
	tm.RemoveTargets(expired)

	return pt
}
