package main

import (
 "net"
 "testing"
)

func TestAdminNetworkModes(t *testing.T) {
 for _, tc := range []struct{ mode, cidrs string }{{"", ""}, {"", "0.0.0.0/0"}, {"restricted", "::/0"}, {"public", "127.0.0.1/32"}, {"typo", "127.0.0.1/32"}} {
  if _, err := adminNetworks(tc.mode, tc.cidrs); err == nil { t.Fatalf("accepted invalid config: %+v", tc) }
 }
 networks, err := adminNetworks("public", "")
 if err != nil { t.Fatal(err) }
 for _, raw := range []string{"203.0.113.7", "2001:db8::7"} {
  allowed := false
  for _, n := range networks { allowed = allowed || n.Contains(net.ParseIP(raw)) }
  if !allowed { t.Fatalf("public access denied: %s", raw) }
 }
 for _, n := range networks { if n.Contains(nil) { t.Fatal("invalid client accepted") } }
 restricted, err := adminNetworks("", "127.0.0.1/32")
 if err != nil || len(restricted) != 1 || restricted[0].Contains(net.ParseIP("203.0.113.7")) { t.Fatal("restricted default changed", err) }
}
