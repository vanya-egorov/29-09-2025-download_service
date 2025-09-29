package job

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusQueued      Status = "queued"
	StatusDownloading Status = "downloading"
	StatusCompleted   Status = "completed"
	StatusFailed      Status = "failed"
)

type file struct {
	url        string `json:"url"`
	name       string `json:"name"`
	downloaded bool   `json:"downloaded"`
	error      string `json:"error"`
}

type Job struct {
	ID        string    `json:"id"`
	URLs      []string  `json:"urls"`
	Status    Status    `json:"status"`
	files     []*file   `json:"files"`
	createdAt time.Time `json:"created_at"`
	Error     string    `json:"error"`
}

func NewJob(urls []string) *Job {
	files := make([]*file, len(urls))
	for i, url := range urls {
		fileName := filepath.Base(url)
		files[i] = &file{
			url:        url,
			name:       fileName,
			downloaded: false,
			error:      "",
		}
	}

	return &Job{
		ID:        uuid.New().String(),
		URLs:      urls,
		Status:    StatusQueued,
		files:     files,
		createdAt: time.Now(),
		Error:     "",
	}
}

func (j *Job) countCompletedFiles() int {
	count := 0
	for _, f := range j.files {
		if f.downloaded {
			count++
		}
	}
	return count
}

func (j *Job) process(downloadsDir string) {
	j.Status = StatusDownloading
	failed := false

	for _, f := range j.files {
		if f.downloaded {
			continue
		}

		err := downloadFile(f, downloadsDir)
		if err != nil {
			f.error = err.Error()
			failed = true
		} else {
			f.downloaded = true
		}
	}

	if !failed {
		j.Status = StatusCompleted
	} else {
		j.Status = StatusFailed
		j.Error = fmt.Sprintf("some files failed to download. %d of %d completed.", j.countCompletedFiles(), len(j.files))
	}
}

func downloadFile(f *file, downloadsDir string) error {
	resp, err := http.Get(f.url)
	if err != nil {
		return fmt.Errorf("failed to make http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	finalFilename := filepath.Base(f.url)
	if finalFilename == "" || finalFilename == "." || finalFilename == "/" {
		finalFilename = uuid.New().String()
	}

	f.name = finalFilename
	filePath := filepath.Join(downloadsDir, finalFilename)

	out, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filePath, err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		os.Remove(filePath)
		return fmt.Errorf("failed to copy content: %w", err)
	}

	return nil
}

type JobStatusResponse struct {
	ID             string `json:"id"`
	Status         Status `json:"status"`
	FilesCompleted int    `json:"files_completed"`
	FilesTotal     int    `json:"files_total"`
	Error          string `json:"error,omitempty"`
}

func (j *Job) toStatusResponse() JobStatusResponse {
	return JobStatusResponse{
		ID:             j.ID,
		Status:         j.Status,
		FilesCompleted: j.countCompletedFiles(),
		FilesTotal:     len(j.files),
		Error:          j.Error,
	}
}
