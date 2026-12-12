package internet

import "testing"

func TestParseDialModeFakeSni(t *testing.T) {
	// the option's own forms are tested in package decoy
	for _, in := range []string{"Decoy222.auto.chatgpt.com", "Decoy222.17.a.b.example.com", "Decoy222.fullhello.md5.chatgpt.com"} {
		if opts, err := parseDialMode(in); err != nil || opts.fakeSni == nil {
			t.Errorf("%s: %+v, %v", in, opts, err)
		}
	}
	for _, bad := range []string{
		"Decoy222", "Decoy222.auto", "Decoy222.auto.", "Decoy222.0.a.com", "Decoy222.256.a.com",
		"Decoy222.fast.a.com", "Decoy222.auto.1.2.3.4", "Decoy222.auto.a.com.", "Decoy222.auto.a b.com",
		// acts on the same first write as oob and ttl
		"Decoy222.auto.a.com;oob.0", "ttl.1;Decoy222.auto.a.com", "Decoy222.auto.a.com;Decoy222.5.b.com",
	} {
		if _, err := parseDialMode(bad); err == nil {
			t.Errorf("%s must be refused", bad)
		}
	}
	if opts, err := parseDialMode("oob.0;ttl.1,10"); err != nil || opts.fakeSni != nil {
		t.Errorf("oob and ttl alone: %+v, %v", opts, err)
	}
}

// A dialMode with the option's old name must fail the config load, not every dial.
func TestCheckDialModeRefusesTheOldName(t *testing.T) {
	if _, err := CheckDialMode("Spoof222.auto.chatgpt.com"); err == nil {
		t.Error("the old name must be refused when the config is built")
	}
	if ok, err := CheckDialMode("Decoy222.auto.chatgpt.com"); !ok || err != nil {
		t.Errorf("Decoy222: %v, %v", ok, err)
	}
	if ok, err := CheckDialMode("oob.0"); ok || err != nil {
		t.Errorf("oob alone: %v, %v", ok, err)
	}
}
