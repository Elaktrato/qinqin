package exampacks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// strictMembers holds raw JSON to the exact shape of t, as the Node build does (scripts/build-exam-pack.mjs): no
// member is null (only an absent member means none or the default), and every member of an object read into a struct
// is spelled as its json name, letter case included (encoding/json alone matches any case). Unknown members are the
// decoder's to refuse (DisallowUnknownFields); a map's keys (explanations, instructions) are free.
func strictMembers(raw []byte, t reflect.Type) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return err
	}
	return strictValue(v, t, "")
}

func strictValue(v any, t reflect.Type, where string) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if v == nil {
		return fmt.Errorf("%s is null; leave it out", strings.TrimPrefix(where, "."))
	}
	switch t.Kind() {
	case reflect.Struct:
		obj, ok := v.(map[string]any)
		if !ok {
			return nil // the decoder refuses a wrong kind
		}
		fields := map[string]reflect.Type{}
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name != "" && name != "-" {
				fields[name] = f.Type
			}
		}
		if err := presence(obj, t, where); err != nil {
			return err
		}
		for k, x := range obj {
			ft, ok := fields[k]
			if !ok {
				return fmt.Errorf("%s: unknown member %q", strings.TrimPrefix(where, "."), k)
			}
			if err := strictValue(x, ft, where+"."+k); err != nil {
				return err
			}
		}
	case reflect.Slice:
		list, ok := v.([]any)
		if !ok {
			return nil
		}
		for i, x := range list {
			if err := strictValue(x, t.Elem(), fmt.Sprintf("%s[%d]", where, i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		obj, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		for k, x := range obj {
			if err := strictValue(x, t.Elem(), where+"."+k); err != nil {
				return err
			}
		}
	}
	return nil
}

// DecodeItem reads one item as exam.json holds it, by the same rules as Parse (the contract fixture's reader).
func DecodeItem(raw []byte) (Item, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var it Item
	if err := dec.Decode(&it); err != nil {
		return Item{}, err
	}
	return it, strictMembers(raw, reflect.TypeFor[Item]())
}

// presence: a member that is there counts, even when empty (as in the Node build): an item holding questions (a
// passage or a bank) has none of a question's members at its top, and tests name a word or a grammar lesson, not both.
func presence(obj map[string]any, t reflect.Type, where string) error {
	where = strings.TrimPrefix(where, ".")
	has := func(k string) bool { _, ok := obj[k]; return ok }
	switch t {
	case reflect.TypeFor[Item]():
		if has("passage") || has("bank") || has("questions") {
			for _, k := range []string{"stem", "choices", "answer", "order", "accept", "explanation", "tests"} {
				if has(k) {
					return fmt.Errorf("%s: an item that holds questions has no %q at its top", where, k)
				}
			}
		}
	case reflect.TypeFor[Tests]():
		if has("word") && has("grammar") {
			return fmt.Errorf("%s: tests names a word and a grammar lesson: one at most", where)
		}
	}
	return nil
}
