package platform

import (
	"fmt"
	"runtime"
	"time"

	"github.com/Masterminds/semver/v3"
)

type Mode uint8

const (
	MODE_UNKNOWN Mode = iota

	MODE_RELEASE
	MODE_DEBUG
)

var (
	build_name  string = ""
	build_mode  string = ""
	build_built string = ""

	build_tag    string = ""
	build_commit string = ""
)

func GetName() string {
	return build_name
}
func GetTag() *semver.Version {
	v, err := semver.NewVersion(build_tag)
	if err != nil {
		return semver.MustParse("0.0.0-untracked")
	}
	return v
}
func GetCommit() string {
	return build_commit
}
func GetMode() Mode {
	switch build_mode {
	case "release":
		return MODE_RELEASE
	case "debug":
		return MODE_DEBUG

	case "true":
		return MODE_RELEASE
	case "false":
		return MODE_DEBUG
	}
	return MODE_UNKNOWN
}
func GetBuilt() time.Time {
	t, err := time.Parse(time.DateTime, build_built)
	if err != nil {
		return time.Time{}
	}
	return t
}
func GetTarget() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}
func GetTargetOS() string {
	return runtime.GOOS
}
func GetTargetArch() string {
	return runtime.GOARCH
}
func GetApplicationLabel() string {
	var suffix = ""
	if GetMode() == MODE_DEBUG {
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
