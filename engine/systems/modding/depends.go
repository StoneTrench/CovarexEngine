package modding

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Masterminds/semver/v3"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
)

var (
	// ErrModuleConflictExists when a module exists but it shouldn't.
	ErrModuleConflictExists = errors.New("incompatible modules")
	// ErrModuleConflictExists when a module doesn't exist, but it should.
	ErrModuleRequiredMissing = errors.New("missing module")

	// ErrModuleShouldLoadAfter when the target module should load before this module, but doesn't.
	ErrModuleShouldLoadAfter = errors.New("this module should load after the target module")
	// ErrModuleShouldLoadBefore when the target module should load after this module, but doesn't
	ErrModuleShouldLoadBefore = errors.New("this module should load before the target module")

	// ErrGraphHasCycle when the modules cannot be sorted, because LoadBefore and LoadAfter created a cycle.
	ErrGraphHasCycle = errors.New("dependency loading order graph has at least one cycle")
	// ErrGraphSelfReferencial when a LoadAfter or LoadBefore contains the ModuleId.
	ErrGraphSelfReferencial = errors.New("module references itself in the load ordering")
)

// IssueSeverity is the severity level of the dependency issue.
type IssueSeverity uint8

const (
	IssueSeverityInfo IssueSeverity = iota
	IssueSeverityWarning
	IssueSeverityError
)

// DependencyInfo implements the error interface, and is used to represent issues collected by the dependency resolver and similar systems.
type DependencyInfo struct {
	// ModuleId is the unique identifier of the guest module that has the issue.
	ModuleId string

	// TargetId is the unique identifier of the guest module with which ModuleId has an issue with.
	TargetId string

	// Op is the kind of issue it has, the check that was failed.
	Op string

	// Err is an explanation of the issue.
	Err error

	// Severity is the severity of the issue.
	Severity IssueSeverity
}

func (e *DependencyInfo) Error() string {
	res := e.Err.Error()

	if len(e.Op) > 0 {
		res = fmt.Sprintf("%s: %s", e.Op, res)
	}

	if e.ModuleId != e.TargetId {
		res = fmt.Sprintf("%q has a problem with %q: %s", e.ModuleId, e.TargetId, res)
	} else {
		res = fmt.Sprintf("%q has a problem: %s", e.ModuleId, res)
	}

	return res
}

func (e *DependencyInfo) Unwrap() error {
	return e.Err
}

const (
	// checkforNotExists makes a DependencyIssue error if the module exists.
	checkforNotExists uint8 = iota
	// checkforExists makes a DependencyIssue error if the module does not exist.
	checkforExists
)

func validate_map(coll HeaderCollection, issues *[]DependencyInfo, cnst map[string]semver.Constraints, mod_id string, op string, severity IssueSeverity, checkfor uint8) {
	for other_id, constraint := range cnst {
		other, other_exists := coll.mapping[other_id]
		var err error

		switch checkfor {
		case checkforNotExists:
			if other_exists {
				head := coll.headers[other]
				if ok := constraint.Check(head.Version); ok {
					err = ErrModuleConflictExists
				}
			}
		case checkforExists:
			if other_exists {
				head := coll.headers[other]
				if ok, errs := constraint.Validate(head.Version); !ok {
					err = errors.Join(errs...)
				}
			} else {
				err = ErrModuleRequiredMissing
			}
		}

		if err != nil {
			*issues = append(*issues, DependencyInfo{
				ModuleId: mod_id,
				TargetId: other_id,
				Op:       op,
				Severity: severity,
				Err:  err,
			})
		}
	}
}
func single_mod_check_issues(coll HeaderCollection, issues *[]DependencyInfo, h *GuestModuleHeader) {
	game_version := platform.GetTag()

	// check game version
	if ok, errs := h.Compat.HostVersion.Validate(game_version); !ok {
		*issues = append(*issues, DependencyInfo{
			ModuleId: h.ModuleId,
			TargetId: h.ModuleId,
			Op:       "check host version",
			Severity: IssueSeverityError,
			Err:  errors.Join(errs...),
		})
	}

	// check exists
	validate_map(
		coll, issues, h.Compat.Depends,
		h.ModuleId, "check depends", IssueSeverityError, checkforExists,
	)
	validate_map(
		coll, issues, h.Compat.Recommends,
		h.ModuleId, "check recommends", IssueSeverityWarning, checkforExists,
	)
	validate_map(
		coll, issues, h.Compat.Suggests,
		h.ModuleId, "check suggests", IssueSeverityInfo, checkforExists,
	)
	validate_map(
		coll, issues, h.Compat.Conflicts,
		h.ModuleId, "check conflicts", IssueSeverityWarning, checkforNotExists,
	)
	validate_map(
		coll, issues, h.Compat.Breaks,
		h.ModuleId, "check breaks", IssueSeverityError, checkforNotExists,
	)

	// check order
	// something something topological sort
	mod_index := coll.mapping[h.ModuleId]
	for _, other_id := range h.Compat.LoadAfter {
		if h.ModuleId == other_id {
			*issues = append(*issues, DependencyInfo{
				ModuleId: h.ModuleId,
				Op:       "check load after",
				Severity: IssueSeverityError,
				Err:  ErrGraphSelfReferencial,
			})
		} else if other_index, exists := coll.mapping[other_id]; exists {
			if other_index > mod_index {
				*issues = append(*issues, DependencyInfo{
					ModuleId: h.ModuleId,
					TargetId: other_id,
					Op:       "check load after",
					Severity: IssueSeverityError,
					Err:  ErrModuleShouldLoadAfter,
				})
			}
		}
	}
	for _, other_id := range h.Compat.LoadBefore {
		if h.ModuleId == other_id {
			*issues = append(*issues, DependencyInfo{
				ModuleId: h.ModuleId,
				Op:       "check load before",
				Severity: IssueSeverityError,
				Err:  ErrGraphSelfReferencial,
			})
		} else if other_index, exists := coll.mapping[other_id]; exists {
			if other_index < mod_index {
				*issues = append(*issues, DependencyInfo{
					ModuleId: h.ModuleId,
					TargetId: other_id,
					Op:       "check load before",
					Severity: IssueSeverityError,
					Err:  ErrModuleShouldLoadBefore,
				})
			}
		}
	}

}

// CheckForHeaderIssues analyzes the guest module list, and returns a list of dependency issues that it finds.
func CheckForHeaderIssues(coll HeaderCollection) []DependencyInfo {
	issues := []DependencyInfo{}

	for i := range coll.headers {
		h := &coll.headers[i]
		single_mod_check_issues(coll, &issues, h)
	}

	return issues
}

// OrderModules computes the correct order of the headers inside HeaderCollection based on the LoadBefore and LoadAfter lists of the headers.
// However it doesn't sort them.
//
// If it finds a cycle, returns ErrGraphHasCycle. It still returns the ordering that it found.
//
// It returns an ordering, which maps the current index of the header to the new index of the header.
// There is an ApplyOrdering utility function in core/slices that reorders and array using it.
func OrderModules(coll HeaderCollection) ([]int, error) {
	incomingEdges := make([]int, coll.Len())
	outgoingEdges := make([][]int, coll.Len())

	// compute edges
	for n := range coll.headers {
		h := &coll.headers[n]

		for _, id := range h.Compat.LoadAfter {
			if m, exists := coll.mapping[id]; exists {
				oe := outgoingEdges[m]
				if !slices.Contains(oe, n) {
					incomingEdges[n]++
					outgoingEdges[m] = append(oe, n)
				}
			}
		}
		for _, id := range h.Compat.LoadBefore {
			if m, exists := coll.mapping[id]; exists {
				oe := outgoingEdges[n]
				if !slices.Contains(oe, m) {
					incomingEdges[m]++
					outgoingEdges[n] = append(oe, m)
				}
			}
		}
	}

	// populate open set
	hasNoIncoming := make([]int, 0, coll.Len())
	edgeCount := 0
	for n, edges := range incomingEdges {
		edgeCount += edges
		if edges == 0 {
			hasNoIncoming = append(hasNoIncoming, n)
		}
	}

	// b-begin
	ordering := make([]int, 0, coll.Len())
	for len(hasNoIncoming) > 0 {
		// remove last (n) from S
		last_index := len(hasNoIncoming) - 1
		n := hasNoIncoming[last_index]
		hasNoIncoming = hasNoIncoming[:last_index]

		// add n to L
		ordering = append(ordering, n)

		for _, m := range outgoingEdges[n] {
			incomingEdges[m]--
			edgeCount--
			if incomingEdges[m] == 0 {
				hasNoIncoming = append(hasNoIncoming, m)
			}
		}
		outgoingEdges[n] = nil
	}

	if edgeCount > 0 {
		return ordering, ErrGraphHasCycle
	}

	return ordering, nil
}
