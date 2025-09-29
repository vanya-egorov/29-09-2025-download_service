package job

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	defaultWorkerPoolSize = 5
	dataStoragePath       = "data"
	stateFileName         = "jobs_state.json"
)

type Manager struct {
	jobs         sync.Map
	jobQueue     chan *Job
	workerWG     sync.WaitGroup
	stopChan     chan struct{}
	persistFreq  time.Duration
	downloadsDir string
	stopOnce     sync.Once
}

func NewManager(downloadsDir string) *Manager {
	if _, err := os.Stat(downloadsDir); os.IsNotExist(err) {
		os.MkdirAll(downloadsDir, 0755)
	}
	os.MkdirAll(dataStoragePath, 0755)

	m := &Manager{
		jobQueue:     make(chan *Job, 100),
		jobs:         sync.Map{},
		stopChan:     make(chan struct{}),
		persistFreq:  10 * time.Second,
		downloadsDir: downloadsDir,
	}
	m.loadState()
	m.startWorkers()
	m.startPersister()
	return m
}

func (s *Manager) startWorkers() {
	for i := 0; i < defaultWorkerPoolSize; i++ {
		s.workerWG.Add(1)
		go s.downloaderWorker()
	}
}

func (s *Manager) startPersister() {
	go func() {
		ticker := time.NewTicker(s.persistFreq)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.saveState()
			case <-s.stopChan:
				return
			}
		}
	}()
}

func (s *Manager) downloaderWorker() {
	defer s.workerWG.Done()
	for {
		select {
		case job, ok := <-s.jobQueue:
			if !ok {
				return
			}
			job.process(s.downloadsDir)
			s.saveState()
		case <-s.stopChan:
			return
		}
	}
}

func (s *Manager) EnqueueJob(urls []string) *Job {
	j := NewJob(urls)
	s.jobs.Store(j.ID, j)
	s.jobQueue <- j
	return j
}

func (s *Manager) GetJobStatus(id string) (JobStatusResponse, bool) {
	if val, ok := s.jobs.Load(id); ok {
		j := val.(*Job)
		return j.toStatusResponse(), true
	}
	return JobStatusResponse{}, false
}

func (s *Manager) Stop(ctx context.Context) {
	s.stopOnce.Do(func() {
		close(s.jobQueue)

		close(s.stopChan)

		s.workerWG.Wait()

		s.saveState()
	})
}

func (s *Manager) saveState() {
	var savableJobs []*Job
	s.jobs.Range(func(key, value interface{}) bool {
		j := value.(*Job)
		if j.Status == StatusQueued || j.Status == StatusDownloading {
			savableJobs = append(savableJobs, j)
		}
		return true
	})

	data, err := json.Marshal(savableJobs)
	if err != nil {
		return
	}

	filePath := filepath.Join(dataStoragePath, stateFileName)
	os.WriteFile(filePath, data, 0644)
}

func (s *Manager) loadState() {
	filePath := filepath.Join(dataStoragePath, stateFileName)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var loadedJobs []*Job
	err = json.Unmarshal(data, &loadedJobs)
	if err != nil {
		return
	}

	for _, j := range loadedJobs {
		s.jobs.Store(j.ID, j)
		if j.Status == StatusQueued || j.Status == StatusDownloading {
			j.Status = StatusQueued
			s.jobQueue <- j
		}
	}
	os.Remove(filePath)
}
