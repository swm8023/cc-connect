package core

import (
	"errors"
	"time"
)

var errCronDisabled = errors.New("cron module has been removed")

type CronJob struct {
	ID          string
	Project     string
	SessionKey  string
	CronExpr    string
	Prompt      string
	Description string
	Enabled     bool
	Silent      *bool
	CreatedAt   time.Time
	LastRun     time.Time
	LastError   string
}

type CronStore struct{}

func NewCronStore(dataDir string) (*CronStore, error) { return nil, errCronDisabled }
func (s *CronStore) Add(job *CronJob) error           { return errCronDisabled }
func (s *CronStore) Remove(id string) bool            { return false }
func (s *CronStore) SetEnabled(id string, enabled bool) bool {
	return false
}
func (s *CronStore) MarkRun(id string, err error)        {}
func (s *CronStore) List() []*CronJob                    { return nil }
func (s *CronStore) ListByProject(project string) []*CronJob { return nil }
func (s *CronStore) ListBySessionKey(sessionKey string) []*CronJob {
	return nil
}
func (s *CronStore) Get(id string) *CronJob { return nil }

type CronScheduler struct{}

func NewCronScheduler(store *CronStore) *CronScheduler            { return nil }
func (cs *CronScheduler) RegisterEngine(name string, e *Engine)   {}
func (cs *CronScheduler) SetDefaultSilent(silent bool)            {}
func (cs *CronScheduler) IsSilent(job *CronJob) bool              { return false }
func (cs *CronScheduler) Start() error                            { return errCronDisabled }
func (cs *CronScheduler) Stop()                                   {}
func (cs *CronScheduler) AddJob(job *CronJob) error              { return errCronDisabled }
func (cs *CronScheduler) RemoveJob(id string) bool               { return false }
func (cs *CronScheduler) EnableJob(id string) error              { return errCronDisabled }
func (cs *CronScheduler) DisableJob(id string) error             { return errCronDisabled }
func (cs *CronScheduler) Store() *CronStore                      { return nil }
func (cs *CronScheduler) NextRun(jobID string) time.Time         { return time.Time{} }

func GenerateCronID() string { return "" }

func CronExprToHuman(expr string, lang Language) string { return expr }
