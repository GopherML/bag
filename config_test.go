package bag

import "testing"

func TestConfigValidateDefaults(t *testing.T) {
	var cfg Config
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}

	want := Config{
		NGramSize:          DefaultNGramSize,
		NGramType:          DefaultNGramType,
		SmoothingParameter: DefaultSmoothingParameter,
	}
	if cfg != want {
		t.Errorf("validated config = %+v, want %+v", cfg, want)
	}
}
