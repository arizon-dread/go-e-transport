package models

type Config struct {
	Recipients           []Recipient       `yaml:"recipients"`
	ContinuousMonitoring bool              `yaml:"continuous-monitoring"`
	Certs                Certs             `yaml:"certs"`
	FolderPaths          map[string]string `yaml:"paths"`
}
type Recipient struct {
	Name     string    `yaml:"name"`
	URL      string    `yaml:"url"`
	Products []Product `yaml:"products"`
}
type Product struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
	Meta  []Meta `yaml:"meta"`
}
type KeyPair struct {
	Cert string `yaml:"cert"`
	Key  string `yaml:"key"`
}
type Certs struct {
	ClientCerts KeyPair `yaml:"client-certs"`
	CATrust     string  `yaml:"ca-trust"`
}
type Meta struct {
	Name  string `yaml:"name,omitempty"`
	Value string `yaml:"value,omitempty"`
}
