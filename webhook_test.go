package yovo

import (
	"strconv"
	"testing"
	"time"
)

func TestConstructEventValid(t *testing.T) {
	secret := "whsec_test"
	payload := []byte(`{"id":"evt_1","type":"payment.paid","createdAt":1710000000,"data":{"paymentId":"pay_1"}}`)
	ts := time.Now().Unix()
	sig := ComputeSignature(secret, ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig

	event, err := ConstructEvent(payload, header, secret)
	if err != nil {
		t.Fatal(err)
	}
	if event.ID != "evt_1" || event.Type != "payment.paid" {
		t.Fatalf("%#v", event)
	}
	var data map[string]any
	if err := event.UnmarshalData(&data); err != nil {
		t.Fatal(err)
	}
	if data["paymentId"] != "pay_1" {
		t.Fatalf("%#v", data)
	}
}

func TestConstructEventMultipleV1(t *testing.T) {
	secret := "whsec_test"
	payload := []byte(`{"id":"evt_1","type":"payment.paid","createdAt":1,"data":{}}`)
	ts := time.Now().Unix()
	good := ComputeSignature(secret, ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=deadbeef,v1=" + good
	if _, err := ConstructEvent(payload, header, secret); err != nil {
		t.Fatal(err)
	}
}

func TestConstructEventStale(t *testing.T) {
	secret := "whsec_test"
	payload := []byte(`{"id":"evt_1","type":"payment.paid","createdAt":1,"data":{}}`)
	ts := time.Now().Add(-10 * time.Minute).Unix()
	sig := ComputeSignature(secret, ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig
	_, err := ConstructEvent(payload, header, secret)
	if err == nil {
		t.Fatal("expected stale error")
	}
	if _, ok := err.(*SignatureVerificationError); !ok {
		t.Fatalf("%T", err)
	}
}

func TestConstructEventWrongSecret(t *testing.T) {
	payload := []byte(`{"id":"evt_1","type":"payment.paid","createdAt":1,"data":{}}`)
	ts := time.Now().Unix()
	sig := ComputeSignature("whsec_a", ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig
	_, err := ConstructEvent(payload, header, "whsec_b")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestConstructEventInvalidJSON(t *testing.T) {
	secret := "whsec_test"
	payload := []byte(`not-json`)
	ts := time.Now().Unix()
	sig := ComputeSignature(secret, ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig
	_, err := ConstructEvent(payload, header, secret)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestConstructEventToleranceOption(t *testing.T) {
	secret := "whsec_test"
	payload := []byte(`{"id":"evt_1","type":"payment.paid","createdAt":1,"data":{}}`)
	fixed := time.Unix(1_700_000_000, 0)
	ts := fixed.Add(-2 * time.Second).Unix()
	sig := ComputeSignature(secret, ts, payload)
	header := "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig
	_, err := ConstructEvent(payload, header, secret, WithTolerance(1), withNow(func() time.Time { return fixed }))
	if err == nil {
		t.Fatal("expected tolerance failure")
	}
	_, err = ConstructEvent(payload, header, secret, WithTolerance(5), withNow(func() time.Time { return fixed }))
	if err != nil {
		t.Fatal(err)
	}
}
