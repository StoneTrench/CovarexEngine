package modding

import (
	"encoding/json"
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/StoneTrench/CovarexEngine/engine/resources"
)

type json_schema struct {
	SchemaVersion int `json:"schemaVersion"`
}
type json_v1 struct {
	ModuleId   string `json:"moduleid"`
	ModVersion string `json:"version"`

	Links map[string]string `json:"links"`

	Compat struct {
		GameVersion string `json:"gameversion"`

		Depends    map[string]string `json:"depends"`
		Recommends map[string]string `json:"recommends"`
		Suggests   map[string]string `json:"suggests"`
		Conflicts  map[string]string `json:"conflicts"`
		Breaks     map[string]string `json:"breaks"`

		LoadAfter  []string `json:"loadafter"`
		LoadBefore []string `json:"loadbefore"`
	} `json:"compat"`
}

// GuestModuleHeader is the header of
type GuestModuleHeader struct {
	// ModuleId is the unique identifier of the module. Between updates this should stay the same.
	// It is used to find the module, and is the name assigned to the guest wasm module.
	ModuleId string

	// Version is the version of the module. This is used for dependency resolution.
	Version *semver.Version

	// Links can contain links to source-code, an issues page, webpage of the developers etc.
	// Or other textual information.
	Links map[string]string

	// Compat contains constraints that the module list and the host.
	Compat struct {
		// HostVersion denotes which host version is required.
		HostVersion semver.Constraints

		// Depends throws an error when the key ModuleId is missing.
		Depends map[string]semver.Constraints
		// Recommends throws a warning when the key ModuleId is missing.
		Recommends map[string]semver.Constraints
		// Suggests prints info when the key ModuleId is missing.
		Suggests map[string]semver.Constraints
		// Conflicts throws a warning when the key ModuleId exists.
		Conflicts map[string]semver.Constraints
		// Breaks throws an error when the key ModuleId exists.
		Breaks map[string]semver.Constraints

		// LoadAfter means that this module should load after the given modules with the Ids, if these modules exist.
		// Your mod should load after the listed mod.
		// So the index of the listed mod should be smaller than your mod's index.
		// On the load order graph, these represent incoming edges.
		LoadAfter []string
		// LoadAfter means that this module should load before the given modules with the Ids, if these modules exist.
		// Your mod should load before the listed mod.
		// So the index of the listed mod should be greater than your mod's index.
		// On the load order graph, these represent outgoing edges.
		LoadBefore []string
	}
}

// ParseDependencies converts the raw constraints per module into semver constraints.
//
//	map[ModuleId]ConstraintString -> map[ModuleId]Constraint
//
// It also validates the ModuleIds to make sure they are valid Names.
// If src is nil, no error is returned.
func ParseDependencies(dst map[string]semver.Constraints, src map[string]string) error {
	if dst == nil {
		return fmt.Errorf("dst map was nil")
	}
	if src == nil {
		return nil
	}

	for mod_id, vrsn := range src {
		if err := resources.IsNameInvalidError(mod_id); err != nil {
			return err
		}
		v, err := semver.NewConstraint(vrsn)
		if err != nil {
			return err
		}
		dst[mod_id] = *v
	}
	return nil
}

// ParseJsonHeaderExtra parses the header based on its schemaVersion, and tries to parse the extra data too.
// If out_extra is nil, it will not try to parse any extra data.
//
// Currently there's only schemaVersion: 1.
func ParseJsonHeaderExtra[T any](data_json []byte, out *GuestModuleHeader, out_extra *T) error {
	if out == nil {
		return fmt.Errorf("argument out was nil")
	}

	if out_extra != nil {
		err := json.Unmarshal(data_json, out_extra)
		if err != nil {
			return fmt.Errorf("extra header: %w", err)
		}
	}

	var schema json_schema
	err := json.Unmarshal(data_json, &schema)
	if err != nil {
		return fmt.Errorf("schema header: %w", err)
	}

	ver := schema.SchemaVersion

	switch ver {
	case 1:
		err := parse_json_v1(data_json, out)
		if err != nil {
			return fmt.Errorf("failed to parse json v%d: %w", ver, err)
		}
	default:
		return fmt.Errorf("invalid schema v%d", ver)
	}

	return nil
}

// ParseJsonHeader just a shorthand for ParseJsonHeaderExtra without any extra data.
func ParseJsonHeader(data_json []byte, out *GuestModuleHeader) error {
	return ParseJsonHeaderExtra[any](data_json, out, nil)
}

func parse_json_v1(data_json []byte, out *GuestModuleHeader) error {
	var head json_v1
	err := json.Unmarshal(data_json, &head)
	if err != nil {
		return fmt.Errorf("header: %w", err)
	}

	*out = GuestModuleHeader{}
	if err := resources.IsNameInvalidError(head.ModuleId); err != nil {
		return fmt.Errorf("modid: %w", err)
	}
	out.ModuleId = head.ModuleId
	out.Version, err = semver.NewVersion(head.ModVersion)
	if err != nil {
		return fmt.Errorf("version: %w", err)
	}

	out.Links = head.Links

	game_version, err := semver.NewConstraint(head.Compat.GameVersion)
	if err != nil {
		return fmt.Errorf("game version: %w", err)
	}
	out.Compat.HostVersion = *game_version
	out.Compat.Depends = make(map[string]semver.Constraints)
	if err := ParseDependencies(out.Compat.Depends, head.Compat.Depends); err != nil {
		return fmt.Errorf("depends list: %w", err)
	}
	out.Compat.Recommends = make(map[string]semver.Constraints)
	if err := ParseDependencies(out.Compat.Recommends, head.Compat.Recommends); err != nil {
		return fmt.Errorf("recommends list: %w", err)
	}
	out.Compat.Suggests = make(map[string]semver.Constraints)
	if err := ParseDependencies(out.Compat.Suggests, head.Compat.Suggests); err != nil {
		return fmt.Errorf("suggests list: %w", err)
	}
	out.Compat.Conflicts = make(map[string]semver.Constraints)
	if err := ParseDependencies(out.Compat.Conflicts, head.Compat.Conflicts); err != nil {
		return fmt.Errorf("conflicts list: %w", err)
	}
	out.Compat.Breaks = make(map[string]semver.Constraints)
	if err := ParseDependencies(out.Compat.Breaks, head.Compat.Breaks); err != nil {
		return fmt.Errorf("breaks list: %w", err)
	}

	out.Compat.LoadAfter = head.Compat.LoadAfter
	out.Compat.LoadBefore = head.Compat.LoadBefore
	return nil
}
