package models

type Config struct {
	Recipients           []Recipient       `yaml:"recipients"`
	Products             []Product         `yaml:"products"`
	ContinuousMonitoring bool              `yaml:"continuous-monitoring"`
	Certs                Certs             `yaml:"certs"`
	FolderPaths          map[string]string `yaml:"paths"`
}
type Recipient struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
	Meta []Meta `yaml:"meta"`
}
type Product struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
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
	Name        string `yaml:"name"`
	Value       string `yaml:"value"`
	ProductName string `yaml:"product-name"`
}
