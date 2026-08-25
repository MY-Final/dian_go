package votemute

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"dian_go/pkg/qqbot"
)

const voteStateVersion = 1

type jsonVoteRepository struct {
	mu   sync.Mutex
	path string
}

type jsonVoteState struct {
	Version  int              `json:"version"`
	Sequence uint64           `json:"sequence"`
	Votes    []jsonVoteRecord `json:"votes"`
}

type jsonVoteRecord struct {
	ID           string          `json:"id"`
	GroupID      string          `json:"group_id"`
	TargetID     string          `json:"target_id"`
	TargetName   string          `json:"target_name"`
	Deadline     time.Time       `json:"deadline"`
	DurationText string          `json:"duration"`
	Voters       map[string]bool `json:"voters"`
}

func newJSONVoteRepository(dataDir string) VoteRepository {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = "data"
	}
	return &jsonVoteRepository{path: filepath.Join(dataDir, "votemute", "votes.json")}
}

func (r *jsonVoteRepository) Load(ctx context.Context) (VoteState, error) {
	if err := contextError(ctx); err != nil {
		return VoteState{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return VoteState{}, nil
	}
	if err != nil {
		return VoteState{}, fmt.Errorf("read %s: %w", r.path, err)
	}
	var stored jsonVoteState
	if err := json.Unmarshal(data, &stored); err != nil {
		return VoteState{}, fmt.Errorf("decode %s: %w", r.path, err)
	}
	if stored.Version != voteStateVersion {
		return VoteState{}, fmt.Errorf("unsupported vote state version %d in %s", stored.Version, r.path)
	}
	state := VoteState{Sequence: stored.Sequence, Votes: make([]VoteRecord, 0, len(stored.Votes))}
	for index, item := range stored.Votes {
		record, err := decodeVoteRecord(item)
		if err != nil {
			return VoteState{}, fmt.Errorf("decode vote %d in %s: %w", index, r.path, err)
		}
		state.Votes = append(state.Votes, record)
	}
	return state, nil
}

func (r *jsonVoteRepository) Save(ctx context.Context, state VoteState) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := contextError(ctx); err != nil {
		return err
	}
	stored := jsonVoteState{Version: voteStateVersion, Sequence: state.Sequence, Votes: make([]jsonVoteRecord, 0, len(state.Votes))}
	for _, record := range state.Votes {
		encoded, err := encodeVoteRecord(record)
		if err != nil {
			return err
		}
		stored.Votes = append(stored.Votes, encoded)
	}
	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("encode vote state: %w", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return fmt.Errorf("create vote data directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(r.path), ".votes-*.json")
	if err != nil {
		return fmt.Errorf("create vote state temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("secure vote state temporary file: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write vote state: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync vote state: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close vote state temporary file: %w", err)
	}
	if err := os.Rename(temporaryPath, r.path); err != nil {
		// Windows does not replace an existing file with Rename. The target is
		// a known state file, so remove it only for this platform fallback.
		if removeErr := os.Remove(r.path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("replace vote state: %w", err)
		}
		if retryErr := os.Rename(temporaryPath, r.path); retryErr != nil {
			return fmt.Errorf("replace vote state: %w", retryErr)
		}
	}
	return nil
}

func encodeVoteRecord(record VoteRecord) (jsonVoteRecord, error) {
	if record.ID == "" || record.GroupID == "" || record.TargetID == "" || record.Deadline.IsZero() {
		return jsonVoteRecord{}, errors.New("vote record is missing required fields")
	}
	if record.Duration <= 0 {
		return jsonVoteRecord{}, fmt.Errorf("vote %s has invalid duration", record.ID)
	}
	return jsonVoteRecord{ID: record.ID, GroupID: record.GroupID, TargetID: record.TargetID, TargetName: record.TargetName, Deadline: record.Deadline, DurationText: record.Duration.String(), Voters: cloneVotes(record.Voters)}, nil
}

func decodeVoteRecord(record jsonVoteRecord) (VoteRecord, error) {
	duration, err := time.ParseDuration(record.DurationText)
	if err != nil {
		return VoteRecord{}, fmt.Errorf("vote %s has invalid duration %q", record.ID, record.DurationText)
	}
	if record.ID == "" || record.GroupID == "" || record.TargetID == "" || record.Deadline.IsZero() || duration <= 0 {
		return VoteRecord{}, errors.New("vote record is missing required fields")
	}
	return VoteRecord{ID: record.ID, GroupID: record.GroupID, TargetID: record.TargetID, TargetName: record.TargetName, Deadline: record.Deadline, Duration: duration, Voters: cloneVotes(record.Voters)}, nil
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func voteRecord(current *vote) VoteRecord {
	return VoteRecord{ID: current.id, GroupID: string(current.groupID), TargetID: string(current.targetID), TargetName: current.targetName, Deadline: current.deadline, Duration: current.duration, Voters: cloneVotes(current.voters)}
}

func storedVote(record VoteRecord) *vote {
	return &vote{id: record.ID, groupID: qqbot.GroupID(record.GroupID), targetID: qqbot.MemberID(record.TargetID), targetName: record.TargetName, deadline: record.Deadline, duration: record.Duration, voters: cloneVotes(record.Voters)}
}

func parseSequence(id string) uint64 {
	value, _ := strconv.ParseUint(id, 10, 64)
	return value
}
