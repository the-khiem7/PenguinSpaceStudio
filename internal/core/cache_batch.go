package core

import "time"

// InUseMatch is one running image name that uses a cache.
type InUseMatch struct {
	Image string `json:"image"`
	Count int    `json:"count"`
}

// InUseState says whether running processes block or only warn about a cache
// cleanup. Checked is false when the process list could not be read.
type InUseState struct {
	Checked  bool         `json:"checked"`
	Blocked  bool         `json:"blocked"`
	Warning  bool         `json:"warning"`
	Matches  []InUseMatch `json:"matches"`
	Messages []string     `json:"messages"`
}

// CacheCandidate is one row of the multi-select cache review.
type CacheCandidate struct {
	ProviderID   string                     `json:"providerId"`
	Name         string                     `json:"name"`
	Status       ProviderAvailabilityStatus `json:"status"`
	Message      string                     `json:"message"`
	Version      string                     `json:"version,omitempty"`
	Locations    []string                   `json:"locations"`
	Observed     Measurement                `json:"observed"`
	Estimated    Measurement                `json:"estimated"`
	Risk         RiskLevel                  `json:"risk,omitempty"`
	RecoveryCost RecoveryCost               `json:"recoveryCost,omitempty"`
	Consequence  string                     `json:"consequence,omitempty"`
	SizeOnly     bool                       `json:"sizeOnly"`
	Selectable   bool                       `json:"selectable"`
	InUse        InUseState                 `json:"inUse"`
	PlanID       string                     `json:"planId,omitempty"`
}

// CacheReview is one issued multi-select review. Only candidates from this
// review, identified by its ID, can be executed.
type CacheReview struct {
	ID         string           `json:"id"`
	CreatedAt  time.Time        `json:"createdAt"`
	Candidates []CacheCandidate `json:"candidates"`
	// KnownEstimate sums Estimated values of kind estimated-logical over every
	// available candidate; UnknownEstimateCount counts available candidates
	// without one. The UI totals the selected rows itself.
	KnownEstimate        Measurement `json:"knownEstimate"`
	UnknownEstimateCount int         `json:"unknownEstimateCount"`
}

// CacheItemStatus is the result of one selected item in a batch.
type CacheItemStatus string

const (
	CacheItemSucceeded    CacheItemStatus = "succeeded"
	CacheItemSkippedInUse CacheItemStatus = "skipped-in-use"
	CacheItemFailed       CacheItemStatus = "failed"
)

// CacheItemOutcome reports one selected item.
type CacheItemOutcome struct {
	ProviderID      string          `json:"providerId"`
	Name            string          `json:"name"`
	Status          CacheItemStatus `json:"status"`
	Message         string          `json:"message"`
	Before          Measurement     `json:"before"`
	After           Measurement     `json:"after"`
	Freed           Measurement     `json:"freed"`
	InUse           InUseState      `json:"inUse"`
	HistoryRecorded bool            `json:"historyRecorded"`
	// Attempted is true when the cleanup command or deletion was started.
	Attempted bool `json:"attempted"`
}

// VolumeFreeSpace is host free space on one volume before and after a batch.
// It is physical and includes changes made by other programs meanwhile.
type VolumeFreeSpace struct {
	Volume string      `json:"volume"`
	Before Measurement `json:"before"`
	After  Measurement `json:"after"`
}

// CacheBatchOutcome reports a whole multi-select run.
type CacheBatchOutcome struct {
	ReviewID   string             `json:"reviewId"`
	StartedAt  time.Time          `json:"startedAt"`
	FinishedAt time.Time          `json:"finishedAt"`
	Items      []CacheItemOutcome `json:"items"`
	// TotalFreed sums Freed over every item whose Freed is measured-logical,
	// including a failed item that freed bytes before failing.
	TotalFreed Measurement `json:"totalFreed"`
	// UnmeasuredItems counts items that ran but whose freed bytes are unknown.
	UnmeasuredItems int               `json:"unmeasuredItems"`
	Succeeded       int               `json:"succeeded"`
	Skipped         int               `json:"skipped"`
	Failed          int               `json:"failed"`
	Volumes         []VolumeFreeSpace `json:"volumes"`
}
