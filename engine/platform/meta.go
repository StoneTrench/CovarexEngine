// Package platform is the lowest level of the engine.
package platform

import (
	"fmt"
	"time"

	"github.com/Masterminds/semver/v3"
)

type Mode uint8

const (
	ModeUnknown Mode = iota

	ModeRelease
	ModeDebug
)

var (
	buildname string = ""
	buildmode string = ""
	buildtime string = ""

	buildtag    string = ""
	buildcommit string = ""

	buildos   string = ""
	buildarch string = ""
)

// GetName returns the name this application was built with.
func GetName() string {
	return buildname
}

// GetTag returns the git tag version for this build.
func GetTag() *semver.Version {
	v, err := semver.NewVersion(buildtag)
	if err != nil {
		return semver.MustParse("0.0.0-untracked")
	}
	return v
}

// GetCommit returns the git commit for this build.
func GetCommit() string {
	return buildcommit
}

// GetMode returns the mode this application was built with.
func GetMode() Mode {
	switch buildmode {
	case "release":
		return ModeRelease
	case "debug":
		return ModeDebug

	case "true":
		return ModeRelease
	case "false":
		return ModeDebug
	}
	return ModeUnknown
}

// GetBuilt returns the timestamp when the application was built.
func GetBuilt() time.Time {
	t, err := time.Parse(time.DateTime, buildtime)
	if err != nil {
		return time.Time{}
	}
	return t
}

// GetTarget returns the target operating system and architecture.
func GetTarget() string {
	return fmt.Sprintf("%s/%s", GetTargetOS(), GetTargetArch())
}

// GetTargetOS returns the target operating system.
func GetTargetOS() string {
	return buildos
}

// GetTargetArch returns the target architecture.
func GetTargetArch() string {
	return buildarch
}

// GetApplicationLabel returns a formatted string, containing the name, version, commit, build timestamp, target, and build mode for this application.
func GetApplicationLabel() string {
	var suffix = ""
	if GetMode() == ModeDebug {
		suffix = " Debug"
	}
	return fmt.Sprintf("%s v%s %s (%s) %s%s",
		GetName(),
		GetTag(),
		GetCommit(),
		GetBuilt().Format(time.DateTime),
		GetTarget(),
		suffix,
	)
}
