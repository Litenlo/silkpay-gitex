package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestApprovedRecipientTransfer(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const quotePath = "/api/transfers/quote"
	const destinations = "/api/transfers/destinations"
	statusTest(t, callTest(t, server, "GET", destinations, nil, nil), http.StatusUnauthorized)
	if list := decodeTest[[]map[string]string](t, callTest(t, server, "GET", destinations, nil, amina), http.StatusOK); len(list) != 1 || list[0]["id"] != "DEMO-OMAR" || list[0]["name"] != "Omar Saleh" {
		t.Fatalf("unexpected approved destinations: %v", list)
	}
	if list := decodeTest[[]map[string]string](t, callTest(t, server, "GET", destinations, nil, omar), http.StatusOK); len(list) != 0 {
		t.Fatalf("leaked another user's destinations: %v", list)
	}
	statusTest(t, callTest(t, server, "POST", quotePath, transferPayload("SP-A-CUR", "SP-B-CUR", "125.50"), amina), http.StatusNotFound)
	statusTest(t, callTest(t, server, "POST", quotePath, transferPayload("SP-B-CUR", "DEMO-OMAR", "125.50"), omar), http.StatusNotFound)
	quote := decodeTest[transferRecord](t, callTest(t, server, "POST", quotePath, transferPayload("SP-A-CUR", "DEMO-OMAR", "125.50"), amina), http.StatusCreated)
	base := "/api/transfers/" + quote.Reference
	statusTest(t, callTest(t, server, "GET", base, nil, omar), http.StatusNotFound)
	statusTest(t, callTest(t, server, "POST", base+"/confirm", nil, omar), http.StatusNotFound)
	if _, err := db.Exec(`CREATE TRIGGER incoming_rollback BEFORE INSERT ON account_activity WHEN NEW.customer_id = 'SP-B'
		BEGIN SELECT RAISE(ABORT, 'incoming rollback test'); END;`); err != nil {
		t.Fatal(err)
	}
	statusTest(t, callTest(t, server, "POST", base+"/confirm", nil, amina), http.StatusInternalServerError)
	for query, want := range map[string]int{
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-CUR'`: 750000,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-B-CUR'`: 100000,
		`SELECT count(*) FROM activity`:                           0,
		`SELECT count(*) FROM account_activity`:                   0,
	} {
		var got int
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Fatalf("rollback %s: got %d (%v), want %d", query, got, err, want)
		}
	}
	if _, err := db.Exec(`DROP TRIGGER incoming_rollback`); err != nil {
		t.Fatal(err)
	}
	payer := decodeTest[transferRecord](t, callTest(t, server, "POST", base+"/confirm", nil, amina), http.StatusOK)
	if payer.Direction != "debit" || payer.DebitFils != 12550 || payer.TargetID != "" || payer.SourceName != "Amina Noor" || payer.TargetName != "Omar Saleh" {
		t.Fatalf("bad payer receipt: %+v", payer)
	}
	if replay := decodeTest[transferRecord](t, callTest(t, server, "POST", base+"/confirm", nil, amina), http.StatusOK); replay != payer {
		t.Fatalf("non-idempotent replay: %+v", replay)
	}
	incoming := decodeTest[map[string]any](t, callTest(t, server, "GET", base, nil, omar), http.StatusOK)
	wantIncoming := map[string]any{"reference": quote.Reference, "postedAt": payer.PostedAt, "currency": "AED", "amountFils": float64(12550), "sourceName": "Amina Noor", "destinationName": "Omar Saleh", "direction": "credit"}
	if !reflect.DeepEqual(incoming, wantIncoming) {
		t.Fatalf("unexpected incoming receipt fields: %v", incoming)
	}
	statusTest(t, callTest(t, server, "GET", base, nil, nil), http.StatusUnauthorized)
	stamp, err := time.Parse(time.RFC3339, payer.PostedAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []struct {
		cookie                    *http.Cookie
		account, direction        string
		balance, income, outgoing int64
	}{{amina, "SP-A-CUR", "debit", 737450, 0, 12550}, {omar, "SP-B-CUR", "credit", 112550, 12550, 0}} {
		statement := decodeTest[accountDetail](t, callTest(t, server, "GET", "/api/accounts/"+side.account, nil, side.cookie), http.StatusOK)
		activity := decodeTest[[]activityItem](t, callTest(t, server, "GET", "/api/activity", nil, side.cookie), http.StatusOK)
		if statement.BalanceFils != side.balance || len(statement.Activity) != 1 || len(activity) != 1 || activity[0].Direction != side.direction || activity[0].Reference != quote.Reference || statement.Activity[0].Reference != quote.Reference {
			t.Fatalf("bad %s ledger: %+v / %+v", side.direction, statement, activity)
		}
		inbox := decodeTest[notificationInbox](t, callTest(t, server, "GET", "/api/notifications", nil, side.cookie), http.StatusOK)
		if len(inbox.Items) != 1 || inbox.Items[0].Direction != side.direction || inbox.Items[0].Reference != quote.Reference ||
			inbox.Items[0].SourceID != "" || inbox.Items[0].DestinationID != "" {
			t.Fatalf("bad notification: %+v", inbox)
		}
		insights := decodeTest[monthlyInsights](t, callTest(t, server, "GET", "/api/insights/monthly?month="+stamp.Format("2006-01"), nil, side.cookie), http.StatusOK)
		if insights.IncomeFils != side.income || insights.OutgoingsFils != side.outgoing {
			t.Fatalf("bad monthly totals: %+v", insights)
		}
	}
	if _, err := db.Exec(`UPDATE customers SET display_name = 'Changed' WHERE id = 'SP-A'`); err != nil {
		t.Fatal(err)
	}
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	restarted := httptest.NewServer(newHandler(reopened, "recipient-restart"))
	defer restarted.Close()
	if saved := decodeTest[map[string]any](t, callTest(t, restarted, "GET", base, nil, omar), http.StatusOK); !reflect.DeepEqual(saved, wantIncoming) {
		t.Fatalf("incoming receipt changed after reopen: %v", saved)
	}
}
