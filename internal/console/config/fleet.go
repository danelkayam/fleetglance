package config

import "time"

const (
	defaultPullInterval = 5 * time.Second
	defaultTimeout      = 2 * time.Second
	MaxShips            = 8
)

type Fleet struct {
	Version      int             `yaml:"version" validate:"required,eq=1"`
	PullInterval time.Duration   `yaml:"pull_interval,omitempty" validate:"min=0"`
	Timeout      time.Duration   `yaml:"timeout,omitempty" validate:"min=0"`
	Ships        map[string]Ship `yaml:"ships" validate:"required,min=1,dive,keys,notempty,endkeys"`
}

type Ship struct {
	URL string `yaml:"url" validate:"required,http_url"`
}

func (f *Fleet) applyDefaults() {
	if f.PullInterval == 0 {
		f.PullInterval = defaultPullInterval
	}
	if f.Timeout == 0 {
		f.Timeout = defaultTimeout
	}
}
