package config

import "time"

type Config struct {
	Target      string        `mapstructure:"target" yaml:"target"`
	Username    string        `mapstructure:"username" yaml:"username"`
	Password    string        `mapstructure:"password" yaml:"password"`
	Port        int           `mapstructure:"port" yaml:"port"`
	Insecure    bool          `mapstructure:"insecure" yaml:"insecure"`
	Interval    time.Duration `mapstructure:"interval" yaml:"interval"`
	ListenAddr  string        `mapstructure:"listen_addr" yaml:"listen_addr"`
	MetricsPath string        `mapstructure:"metrics_path" yaml:"metrics_path"`
}

func Default() *Config {
	return &Config{
		Port:        57400,
		Interval:    30 * time.Second,
		ListenAddr:  ":9443",
		MetricsPath: "/metrics",
		Insecure:    true,
	}
}