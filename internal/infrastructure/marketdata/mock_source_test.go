package marketdata

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

func TestMockSource_Serves12Symbols(t *testing.T) {
	m := NewMockSource(MockConfig{})
	got, err := m.Snapshot(context.Background(), nil)
	if err != nil {
		t.Fatalf("Snapshot=%v", err)
	}
	if len(got) != 12 {
		t.Fatalf("len=%d, muon 12 ma (4 SI + 4 PL + 4 CP)", len(got))
	}
	prev := ""
	for _, q := range got {
		if q.ContractCode <= prev {
			t.Errorf("chua sap theo ma: %q sau %q", q.ContractCode, prev)
		}
		prev = q.ContractCode
		if !q.LastPrice.IsPositive() || !q.BidPrice.IsPositive() || !q.AskPrice.IsPositive() {
			t.Errorf("%s: gia phai duong: %v/%v/%v", q.ContractCode, q.LastPrice, q.BidPrice, q.AskPrice)
		}
		if q.BidPrice.GreaterThanOrEqual(q.AskPrice) {
			t.Errorf("%s: bid %v phai < ask %v", q.ContractCode, q.BidPrice, q.AskPrice)
		}
		if !q.CeilingPrice.GreaterThan(q.FloorPrice) {
			t.Errorf("%s: tran %v phai > san %v", q.ContractCode, q.CeilingPrice, q.FloorPrice)
		}
	}
}

func TestMockSource_VolumeSelfGenerated(t *testing.T) {
	m := NewMockSource(MockConfig{})
	first, _ := m.Snapshot(context.Background(), []string{"SI5COF27"})
	second, _ := m.Snapshot(context.Background(), []string{"SI5COF27"})
	if !second[0].Volume.GreaterThan(first[0].Volume) {
		t.Errorf("volume lan 2 (%v) phai > lan 1 (%v): tu sinh theo lan doc", second[0].Volume, first[0].Volume)
	}
}

func TestMockSource_SetQuoteOverride(t *testing.T) {
	m := NewMockSource(MockConfig{})
	override := port.Quote{ContractCode: "SI5COF27", LastPrice: decimal.NewFromInt(99), BidPrice: decimal.NewFromInt(98), AskPrice: decimal.NewFromInt(100)}
	m.SetQuote(override)
	got, _ := m.Snapshot(context.Background(), []string{"SI5COF27"})
	if !got[0].LastPrice.Equal(decimal.NewFromInt(99)) {
		t.Errorf("LastPrice=%v, muon 99 sau SetQuote", got[0].LastPrice)
	}
}

func TestMockSource_UnknownCodeDropped(t *testing.T) {
	m := NewMockSource(MockConfig{})
	got, err := m.Snapshot(context.Background(), []string{"NOPE26"})
	if err != nil || len(got) != 0 {
		t.Errorf("ma la phai tra rong + nil, duoc %v, %v", got, err)
	}
}

func TestMockSource_SubscribeReceivesSetQuote(t *testing.T) {
	m := NewMockSource(MockConfig{})
	defer m.Close()
	ch, err := m.Subscribe(context.Background())
	if err != nil {
		t.Fatalf("Subscribe=%v", err)
	}
	m.SetQuote(port.Quote{ContractCode: "CP2COF27", LastPrice: decimal.NewFromInt(5)})
	select {
	case q := <-ch:
		if q.ContractCode != "CP2COF27" {
			t.Errorf("nhan %q, muon CP2COF27", q.ContractCode)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout cho tick scripted")
	}
}

func TestMockSource_BasePricesOverride(t *testing.T) {
	m := NewMockSource(MockConfig{BasePrices: map[string]string{"SI5COF27": "70.0000"}})
	got, _ := m.Snapshot(context.Background(), []string{"SI5COF27"})
	want, _ := decimal.NewFromString("70.0000")
	if !got[0].LastPrice.Equal(want) {
		t.Errorf("LastPrice=%v, muon 70.0000 tu BasePrices", got[0].LastPrice)
	}
}
