package config

type Cypher struct {
	Memory      uint32 `envconfig:"MEMORY"      default:"64"`
	Iterations  uint32 `envconfig:"ITERATIONS"  default:"1"`
	Parallelism uint8  `envconfig:"PARALLELISM" default:"1"`
	SaltLength  uint32 `envconfig:"SALT_LENGTH" default:"16"`
	KeyLength   uint32 `envconfig:"KEY_LENGTH"  default:"32"`

	PublicKey  string `split_words:"true" required:"true"`
	PrivateKey string `split_words:"true" required:"true"`
}
