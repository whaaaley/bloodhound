package main

import (
	"github.com/whaaaley/bloodhound/bench/list"
)

// files reads the build texts of the list, each as the list names it and with what stands in it, the people's texts of limits/ and the suite.
func files(path string) (build []found, people, suite []list.Written, err error) {
	all, err := list.Load(path)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, t := range all {
		if t.Part != "build" {
			continue
		}
		body, err := list.Read(path, t)
		if err != nil {
			return nil, nil, nil, err
		}
		build = append(build, found{t, body})
	}
	if people, err = list.Limits(path); err != nil {
		return nil, nil, nil, err
	}
	suite, err = list.Suite(path)
	return build, people, suite, err
}
