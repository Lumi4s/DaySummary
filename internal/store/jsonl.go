package store

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Lumi4s/DaySummary/internal/protocol"
)

func (s *Store) Append(events []protocol.Event) error {
	currentDate := time.Now().Format(time.DateOnly)
	s.mu.Lock()
	defer s.mu.Unlock()
	var timeline = []protocol.Event{}

	// normalization
	for _, e := range events {
		if e.Duration() < 60*time.Second {
			continue
		}

		if n := len(timeline); n > 0 && timeline[n-1].App == e.App && timeline[n-1].Title == e.Title {
			timeline[n-1].End = e.End
			continue
		}
		timeline = append(timeline, e)
	}

	if len(timeline) == 0 {
		return nil
	}

	// saving
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(filepath.Join(s.Dir, currentDate+".jsonl"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)

	for _, e := range timeline {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	log.Printf("Successfully saved batch: %v events.", len(timeline))
	return nil
}
