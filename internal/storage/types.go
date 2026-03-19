package storage

// RequestFile is the YAML schema for a single request file.
type RequestFile struct {
	Name      string            `yaml:"name"`
	Method    string            `yaml:"method"`
	URL       string            `yaml:"url"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Body      string            `yaml:"body,omitempty"`
	PreScript string            `yaml:"pre_script,omitempty"`  // shell, runs before request
	TestScript string           `yaml:"test_script,omitempty"` // Lua, runs after response
}

// RequestItem pairs a parsed RequestFile with its filesystem metadata.
type RequestItem struct {
	Request RequestFile
	Path    string
	Folder  string
}
