package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestRequestRoleOutcome pins what request_role says after the write: granted
// only when midPoint shows an assignment that was not there before, and
// otherwise what the case of this request says. A case that midPoint closed
// at once, or that the caller cannot read, is never a grant.
func TestRequestRoleOutcome(t *testing.T) {
	requestCase := func(oid, state, outcome string) string {
		return `{"oid":"` + oid + `","state":"` + state + `","outcome":"` + outcome + `","objectRef":{"oid":"u-self"},"targetRef":{"oid":"role-su"}}`
	}
	const (
		approve = "http://midpoint.evolveum.com/xml/ns/public/model/approval/outcome#approve"
		reject  = "http://midpoint.evolveum.com/xml/ns/public/model/approval/outcome#reject"
		held    = `{"targetRef":{"oid":"role-su","type":"c:RoleType"}}`
		other   = `{"targetRef":{"oid":"role-x","type":"c:RoleType"}}`
	)
	old := requestCase("case-old", "closed", reject)
	requestWait = time.Millisecond
	for _, tc := range []struct {
		name                           string
		casesBefore, casesAfter        string // "error" answers 403
		assignedBefore, assignedAfter  string // "error" answers 403
		outcome, caseOID, result, text string
	}{
		{name: "waits for approval", casesAfter: requestCase("case-new", "open", ""), outcome: "pending-approval", caseOID: "case-new", result: "pending approval", text: "waiting for approval"},
		{name: "granted with no case", assignedBefore: other, assignedAfter: other + "," + held, outcome: "granted", result: "GRANTED", text: "was GRANTED"},
		{name: "granted beside the case of an earlier request", casesBefore: old, casesAfter: old, assignedAfter: held, outcome: "granted", result: "GRANTED", text: "was GRANTED"},
		{name: "a case closed at once as rejected", casesAfter: requestCase("case-new", "closed", reject), outcome: "rejected", caseOID: "case-new", result: "rejected", text: "was NOT granted"},
		{name: "rejected again beside an earlier case", casesBefore: old, casesAfter: old + "," + requestCase("case-new", "closed", reject), outcome: "rejected", caseOID: "case-new", result: "rejected", text: "was NOT granted"},
		{name: "rejected while the person holds the role for another time", casesAfter: requestCase("case-new", "closed", reject), assignedBefore: held, assignedAfter: held, outcome: "rejected", caseOID: "case-new", result: "rejected", text: "was NOT granted"},
		{name: "a case closed at once as approved", casesAfter: requestCase("case-new", "closed", approve), assignedAfter: held, outcome: "granted", caseOID: "case-new", result: "GRANTED", text: "was GRANTED"},
		{name: "approved and not applied yet", casesAfter: requestCase("case-new", "closed", approve), outcome: "unknown", caseOID: "case-new", result: "unknown", text: "Do not tell the person that they have the role"},
		{name: "asked again while a request is open", casesBefore: requestCase("case-old", "open", ""), casesAfter: requestCase("case-old", "open", ""), outcome: "pending-approval", caseOID: "case-old", result: "pending approval", text: "waiting for approval"},
		{name: "no case and no role", outcome: "unknown", result: "unknown", text: "Do not tell the person that they have the role"},
		{name: "cases the caller may not read", casesBefore: "error", casesAfter: "error", outcome: "unknown", result: "unknown", text: "could not read the approval cases"},
		{name: "cases the caller may not read, and the role came", casesBefore: "error", casesAfter: "error", assignedAfter: held, outcome: "granted", result: "GRANTED", text: "was GRANTED"},
		{name: "a user the caller may not read", assignedBefore: "error", assignedAfter: "error", outcome: "unknown", result: "unknown", text: "Do not tell the person that they have the role"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var written atomic.Int32
			answer := func(before, after, open, end string) http.HandlerFunc {
				return func(w http.ResponseWriter, _ *http.Request) {
					body := before
					if written.Load() > 0 {
						body = after
					}
					if body == "error" {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, open+body+end)
				}
			}
			mux := http.NewServeMux()
			mux.HandleFunc("GET /ws/rest/self", answer("", "", `{"user":{"oid":"u-self","name":"selfuser"}}`, ""))
			mux.HandleFunc("GET /ws/rest/roles/role-su", answer("", "", `{"role":{"oid":"role-su","name":"Superuser","requestable":true}}`, ""))
			mux.HandleFunc("GET /ws/rest/users/u-self", answer(tc.assignedBefore, tc.assignedAfter, `{"user":{"oid":"u-self","name":"selfuser","assignment":[`, `]}}`))
			mux.HandleFunc("PATCH /ws/rest/users/u-self", func(w http.ResponseWriter, _ *http.Request) { written.Add(1); w.WriteHeader(http.StatusAccepted) })
			mux.HandleFunc("POST /ws/rest/cases/search", answer(tc.casesBefore, tc.casesAfter, `{"object":[`, `]}`))
			mux.HandleFunc("GET /ws/rest/cases/{oid}", answer("", "", `{"case":`+caseJSONBody+`}`, ""))
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)

			out, res := callToolText(t, connectRequests(t, srv, true), "request_role", map[string]any{"roleOid": "role-su", "roleName": "Superuser"})
			req, _ := out["request"].(map[string]any)
			caseOID, _ := req["caseOid"].(string)
			result, _ := out["result"].(string)
			if req["outcome"] != tc.outcome || caseOID != tc.caseOID || !strings.HasPrefix(result, tc.result) || !strings.Contains(res, tc.text) {
				t.Errorf("outcome %v, case %q, result %q, text %q", req["outcome"], caseOID, result, res)
			}
			if written.Load() != 1 {
				t.Errorf("%d writes, want one", written.Load())
			}
		})
	}
}
