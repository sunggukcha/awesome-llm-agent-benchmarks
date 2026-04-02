package model

type Benchmark struct {
	Name             string   `yaml:"Name"`
	Alias            string   `yaml:"Alias,omitempty"`
	Src              []string `yaml:"Src,omitempty"`
	Paper            string   `yaml:"Paper,omitempty"`
	Date             string   `yaml:"Date,omitempty"`
	TaskDomain       string   `yaml:"Task Domain,omitempty"`
	SubTask          string   `yaml:"Sub-task,omitempty"`
	DifficultyLevels string   `yaml:"Difficulty Levels,omitempty"`
	EvaluationMethod string   `yaml:"Evaluation Method,omitempty"`
	MetricsReported  string   `yaml:"Metrics Reported,omitempty"`
	TestSetSize      int      `yaml:"Test Set Size,omitempty"`
	Config           string   `yaml:"Config,omitempty"`
	MultiTurn        bool     `yaml:"Multi-Turn"`
	ContextLength    string   `yaml:"Context Length,omitempty"`
	MultiLanguage    string   `yaml:"Multi-Language,omitempty"`
	MultiModal       bool     `yaml:"Multi-Modal"`
	Reproducibility  string   `yaml:"Reproducibility,omitempty"`
	SOTA             string   `yaml:"SOTA (Best Performance),omitempty"`
	UsedBy           []string `yaml:"Used by,omitempty"`
	Extras           string   `yaml:"Extras,omitempty"`
}
