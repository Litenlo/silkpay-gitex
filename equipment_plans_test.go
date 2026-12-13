package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"
)

func TestEquipmentPlanComparison(t *testing.T) {
	db, server, _, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const catalogue = "/api/equipment/"
	const laptop = "SP-E-LAPTOP"
	const drafts = "/api/murabaha/drafts"
	get := func(url string, cookie *http.Cookie) *http.Response {
		return callTest(t, server, http.MethodGet, url, nil, cookie)
	}
	post := func(url string, body map[string]string) *http.Response {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return callTest(t, server, http.MethodPost, url, payload, amina)
	}
	exec := func(statement string) {
		t.Helper()
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	changes := func() int {
		t.Helper()
		var count int
		if err := db.QueryRow(`SELECT total_changes()`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	plans := func(item string) equipmentPlans {
		t.Helper()
		response := get(catalogue+item+"/plans", amina)
		if response.Header.Get("Cache-Control") != "no-store" {
			t.Error("plans are cacheable")
		}
		return decodeTest[equipmentPlans](t, response, http.StatusOK)
	}
	exec(`INSERT INTO equipment VALUES ('OTHER','Work Laptop Kit','',1,550000,30000,3),
		('EMPTY','No eligible plans','',1,300000,0,1), ('PRIVATE','Unavailable','',0,100,0,1);
		INSERT INTO equipment_plans VALUES ('OTHER','extended',33000,3,1),('OTHER','disabled',1,1,0)`)
	baseline := changes()
	statusTest(t, get(catalogue+laptop+"/plans", nil), http.StatusUnauthorized)
	statusTest(t, get(catalogue+"PRIVATE/plans", amina), http.StatusNotFound)
	statusTest(t, get(catalogue+"MISSING/plans", amina), http.StatusNotFound)
	if result := plans("EMPTY"); result.Plans == nil || len(result.Plans) != 0 {
		t.Fatalf("empty options: %+v", result)
	}
	if result := plans("OTHER"); len(result.Plans) != 1 || result.ItemID != "OTHER" || result.Plans[0].CostFils != 550000 || result.Plans[0].ProfitFils != 33000 {
		t.Fatalf("wrong item, disabled plan, or incorrect terms: %+v", result)
	}
	available := plans(laptop)
	if available.ItemID != laptop || available.Currency != "AED" || len(available.Plans) != 2 || available.Plans[0].PlanID != "standard" {
		t.Fatalf("unexpected plans: %+v", available)
	}
	extended := available.Plans[1]
	if extended.PlanID != "extended" || extended.TotalFils != 440000 || extended.FeeFils != 0 || extended.UpfrontFils != 0 || extended.InstallmentCount != 6 ||
		!slices.Equal(extended.Installments, []int64{73334, 73334, 73333, 73333, 73333, 73333}) ||
		!slices.Equal(available.Plans[0].Installments, []int64{110000, 110000, 110000, 110000}) {
		t.Fatalf("incorrect ordered calculations: %+v", available)
	}
	if actual := changes(); actual != baseline {
		t.Fatalf("comparison changed SQLite rows: %d -> %d", baseline, actual)
	}

	body := map[string]string{"itemId": "OTHER", "planId": extended.PlanID, "termsRevision": extended.TermsRevision, "saveKey": "10101010101010101010101010101010"}
	statusTest(t, post(drafts, body), http.StatusConflict)
	body["itemId"] = laptop
	statusTest(t, post(drafts, map[string]string{"itemId": laptop, "planId": "extended"}), http.StatusBadRequest)
	if actual := changes(); actual != baseline {
		t.Fatal("invalid plan request wrote rows")
	}
	exec(`UPDATE equipment_plans SET profit_fils = 42000 WHERE equipment_id = 'SP-E-LAPTOP' AND id = 'extended'`)
	baseline = changes()
	statusTest(t, post(drafts, body), http.StatusConflict)
	if actual := changes(); actual != baseline {
		t.Fatal("stale plan request wrote rows")
	}
	reviewed := plans(laptop)
	if reviewed.Plans[0].ProfitFils != 40000 || reviewed.Plans[1].ProfitFils != 42000 {
		t.Fatal("plan-specific markup not retained")
	}
	body["termsRevision"] = reviewed.Plans[1].TermsRevision
	created := decodeTest[draftDetail](t, post(drafts, body), http.StatusCreated)
	if created.Reference == "" || created.Status != "draft" || created.PlanID != "extended" || created.TermsRevision != body["termsRevision"] || created.TotalFils != 442000 ||
		!slices.Equal(created.Installments, reviewed.Plans[1].Installments) || len(created.Events) != 1 || created.Events[0].Kind != "created" {
		t.Fatalf("incorrect persisted estimate: %+v", created)
	}
	if actual := changes(); actual != baseline+2 {
		t.Fatalf("save did not write exactly one draft and one event: %d -> %d", baseline, actual)
	}
	exec(`UPDATE equipment_plans SET enabled = 0 WHERE equipment_id = 'SP-E-LAPTOP' AND id = 'extended'`)
	baseline = changes()
	if recovered := decodeTest[draftDetail](t, post(drafts, body), http.StatusOK); !reflect.DeepEqual(recovered, created) {
		t.Fatal("lost response did not reconcile to the saved draft")
	}
	fresh := map[string]string{"itemId": laptop, "planId": body["planId"], "termsRevision": body["termsRevision"]}
	statusTest(t, post(drafts, fresh), http.StatusConflict)
	path := drafts + "/" + created.Reference
	statusTest(t, get(path, omar), http.StatusNotFound)
	if loaded := decodeTest[draftDetail](t, get(path, amina), http.StatusOK); !reflect.DeepEqual(loaded, created) {
		t.Fatal("saved plan changed when catalogue changed")
	}
	if actual := changes(); actual != baseline {
		t.Fatal("recovery, rejection or reopening wrote rows")
	}
	for _, stage := range []string{"submitted", "verified", "supplier_purchased", "possession_recorded"} {
		statusTest(t, post(path+"/actions", map[string]string{"action": stage}), http.StatusOK)
	}
	response := decodeTest[offerReview](t, get(path+"/offer", amina), http.StatusOK)
	if response.Offer == nil {
		statusTest(t, callTest(t, server, http.MethodPost, path+"/offer/issue", nil, amina), http.StatusCreated)
		response = decodeTest[offerReview](t, get(path+"/offer", amina), http.StatusOK)
	}
	if response.Offer == nil || response.Offer.TotalFils != 442000 || len(response.Offer.Installments) != 6 {
		t.Fatalf("firm offer lost the selected terms: %+v", response.Offer)
	}
}
