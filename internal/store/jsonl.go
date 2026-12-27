package store

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Lumi4s/DaySummary/internal/protocol"
)

func (s *Store) Append(events []protocol.Event) {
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
		return
	}

	// saving
	if err := os.MkdirAll(filepath.Dir(s.Dir), 0o755); err != nil {
		log.Fatalf("Cant make parent directory: %v", err)
		return
	}

	file, err := os.OpenFile(s.Dir+currentDate+".jsonl", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Printf("%v", err)
		return
	}
	defer file.Close()

	enc := json.NewEncoder(file)

	for _, e := range timeline {
		enc.Encode(e)
	}
	log.Printf("Successfully saved batch: %v events.", len(timeline))
}
