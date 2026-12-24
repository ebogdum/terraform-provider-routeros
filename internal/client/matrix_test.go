package client

import "testing"

func TestTheEmbeddedMatrixIsValid(t *testing.T) {
	if _, err := loadMatrix(); err != nil {
		t.Fatal(err)
	}
}

func TestABrokenMatrixIsReported(t *testing.T) {
	for _, raw := range []string{
		`{`,
		`{"menus":{"/x":{"a":[{"versions":"7.24","wire":"b"}]}}}`,
		`{"menus":{"/x":{"a":[{"versions":">=7.24"}]}}}`,
		`{"menus":{"/x":{"a":[{"boards":["["],"wire":"b"}]}}}`,
	} {
		if _, err := parseMatrix([]byte(raw)); err == nil {
			t.Errorf("%s was accepted", raw)
		}
	}
}

func TestNamesFollowVersionAndBoard(t *testing.T) {
	m, err := loadMatrix()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ menu, prop, board, version, want string }{
		{"/ip/service", "address", "any", "7.23.2", "address"},
		{"/ip/service", "address", "any", "7.24", "available-from"},
		{"/ip/service", "address", "any", "7.24beta3 (testing)", "available-from"},
		{"/ip/service", "address", "any", "", "address"},
		{"/interface/vxlan", "vtep-vrf", "any", "7.19.6", "vrf"},
		{"/interface/vxlan", "vtep-vrf", "any", "7.20", "vtep-vrf"},
		{"/interface/ethernet/switch", "mirror-source", "RB5009UPr+S+", "7.23.3", "mirror-egress-target"},
		{"/interface/ethernet/switch", "mirror-source", "hAP ax^3", "7.23.3", "mirror-source"},
	} {
		got := pickWire(m.Menus[tc.menu][tc.prop], tc.prop, Device{Board: tc.board, Version: tc.version})
		if got != tc.want {
			t.Errorf("%s %s on %s %s = %q, want %q", tc.menu, tc.prop, tc.board, tc.version, got, tc.want)
		}
	}
}

func TestARenamedPropertySurvivesTheRoundTrip(t *testing.T) {
	m, err := loadMatrix()
	if err != nil {
		t.Fatal(err)
	}
	props, d := m.Menus["/ip/service"], Device{Version: "7.24.1"}
	out, _, err := toWire(props, d, nil, Object{"address": "10.0.0.0/8", "name": "ssh"})
	if err != nil {
		t.Fatal(err)
	}
	if out["available-from"] != "10.0.0.0/8" || out["name"] != "ssh" || len(out) != 2 {
		t.Fatalf("wire = %v", out)
	}
	fromWire(props, d, out)
	if out["address"] != "10.0.0.0/8" {
		t.Fatalf("row = %v, want address back", out)
	}
}

func TestTheDevicesOwnListWinsOverTheVersion(t *testing.T) {
	rules := []matrixRule{{Versions: ">=7.24", Wire: "new"}}
	got := wireName(rules, "old", Device{Version: "7.24"}, map[string]bool{"old": true})
	if got != "old" {
		t.Errorf("got %q, want the name the device lists", got)
	}
}

func TestTwoNamesForOnePropertyMustAgree(t *testing.T) {
	props := map[string][]matrixRule{"a": {{Wire: "b"}}}
	if _, _, err := toWire(props, Device{}, nil, Object{"a": "1", "b": "2"}); err == nil {
		t.Error("different values for one property were accepted")
	}
	if _, _, err := toWire(props, Device{}, nil, Object{"a": "1", "b": "1"}); err != nil {
		t.Errorf("equal values: %v", err)
	}
}
