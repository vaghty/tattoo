package publicsite

import "testing"

func TestHostBoundary(t *testing.T) {
	c, err := New("https://vaghty.test", "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		host, name string
		ok         bool
	}{
		{"vaghty.test", "", true}, {"ali.vaghty.test", "ali", true}, {"ali-barber.vaghty.test", "ali-barber", true},
		{"ali_barber.vaghty.test", "", false}, {"www.vaghty.test", "", false}, {"ali.vaghty.test.evil.test", "", false}, {"ali.evil.test", "", false}, {"ali.other.vaghty.test", "", false}, {"ali.vaghty.test:443", "", false}, {"ali.vaghty.test.", "", false},
	} {
		t.Run(tc.host, func(t *testing.T) {
			name, ok := c.Host(tc.host)
			if ok != tc.ok || ok && name != tc.name {
				t.Fatalf("got %q,%v", name, ok)
			}
		})
	}
	if _, err = New("https://vaghty.test", "evil.test"); err == nil {
		t.Fatal("foreign base accepted")
	}
	if _, err = New("https://vaghty.test?", "vaghty.test"); err == nil {
		t.Fatal("query delimiter accepted")
	}
	c, err = New("http://localhost:3000", "localhost")
	if err != nil || c.TenantOrigin("ali") != "http://ali.localhost:3000" {
		t.Fatal("local origin lost", err)
	}
}

func TestCanonicalUsernameAndLegacySeparation(t *testing.T) {
	for _, name := range []string{"ali", "ali-barber", "a01", "a--b"} {
		if !ValidUsername(name) {
			t.Errorf("rejected %s", name)
		}
	}
	for _, name := range []string{"ali_barber", "-ali", "ali-", "al", "1ali", "Ali", "www", "admin", "api", "a.b", "آرایشگر"} {
		if ValidUsername(name) {
			t.Errorf("accepted %s", name)
		}
	}
}
