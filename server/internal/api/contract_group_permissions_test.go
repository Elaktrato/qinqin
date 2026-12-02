package api_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// docs/contracts/group-permissions/api.json (#319): the server's answers
// equal the fixture for the same changes; the caller's own answer has the
// fixture's shape.
func TestGroupPermissionsAPIFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/group-permissions/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Mine struct {
			Answer map[string]map[string]map[string]any `json:"answer"`
		} `json:"mine"`
		AdminDefaults struct {
			Put    map[string]any `json:"put"`
			Answer map[string]any `json:"answer"`
		} `json:"adminDefaults"`
		Group struct {
			AdminPut      map[string]any `json:"adminPut"`
			GroupAdminPut map[string]any `json:"groupAdminPut"`
			Answer        map[string]any `json:"answer"`
		} `json:"group"`
		Denied struct {
			Status int            `json:"status"`
			Answer map[string]any `json:"answer"`
		} `json:"denied"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	e := newPermEnv(t)
	asMap := func(s string) map[string]any {
		var m map[string]any
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		return m
	}
	if got := asMap(e.want("PUT", "/api/admin/permissions", e.root, f.AdminDefaults.Put, 200)); !reflect.DeepEqual(got, f.AdminDefaults.Answer) {
		t.Errorf("defaults:\n got %v\nwant %v", got, f.AdminDefaults.Answer)
	}
	e.want("PUT", "/api/groups/"+e.class+"/permissions", e.ann, f.Group.GroupAdminPut, 200)
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": map[string]string{"changeLanguage": "allow"}}, 200)
	if got := asMap(e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, f.Group.AdminPut, 200)); !reflect.DeepEqual(got, f.Group.Answer) {
		t.Errorf("group:\n got %v\nwant %v", got, f.Group.Answer)
	}
	if got := asMap(e.want("GET", "/api/groups/"+e.class+"/permissions", e.ann, nil, 200)); !reflect.DeepEqual(got, f.Group.Answer) {
		t.Errorf("group admin's view:\n got %v\nwant %v", got, f.Group.Answer)
	}
	mine := asMap(e.want("GET", "/api/account/permissions", e.ben, nil, 200))
	perms, _ := mine["permissions"].(map[string]any)
	if len(perms) != len(f.Mine.Answer["permissions"]) {
		t.Fatalf("mine %v", mine)
	}
	for k, want := range f.Mine.Answer["permissions"] {
		got, _ := perms[k].(map[string]any)
		for field, v := range want {
			if reflect.TypeOf(got[field]) != reflect.TypeOf(v) {
				t.Errorf("mine %s.%s = %v, want a %T", k, field, got[field], v)
			}
		}
	}
	got := asMap(e.want("PUT", "/api/ai/active", e.ben, map[string]any{}, f.Denied.Status))
	if !reflect.DeepEqual(got, f.Denied.Answer) {
		t.Errorf("denied:\n got %v\nwant %v", got, f.Denied.Answer)
	}
}
