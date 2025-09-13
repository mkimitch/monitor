package models

import "time"

type Service struct {
	Name     string   `yaml:"name"`
	Command  []string `yaml:"command"`
	Interval string   `yaml:"interval"`
	Timeout  string   `yaml:"timeout"`
	Retries  int      `yaml:"retries"`
	Contacts []string `yaml:"contacts"`
	Tags     []string `yaml:"tags"`
}

type Config struct {
	Services []Service `yaml:"services"`
}

type CheckResult struct {
	ID         int64
	Service    string
	TS         time.Time
	State      int16   // 0..3
	DurationMS int
	Output     string
}
