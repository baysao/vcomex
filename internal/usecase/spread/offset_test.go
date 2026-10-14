package spread

import (
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

func dec4(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func TestOffset_MaxLeg(t *testing.T) {
	got, err := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetMaxLeg, dec4("0.250000"))
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !got.Equal(dec4("500.0000")) {
		t.Fatalf("MAX_LEG phai = max = 500, got %s", got)
	}
}

func TestOffset_SumDiscount(t *testing.T) {
	// tong 800, rho 0.25 -> 800 x 0.75 = 600
	got, err := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetSumDiscount, dec4("0.250000"))
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got.StringFixed(4) != "600.0000" {
		t.Fatalf("SUM_DISCOUNT phai = 600.0000, got %s", got.StringFixed(4))
	}
}

func TestOffset_BienRho(t *testing.T) {
	// rho=0 -> full tong; rho=1 -> 0
	zero, _ := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetSumDiscount, dec4("0"))
	if zero.StringFixed(4) != "800.0000" {
		t.Fatalf("rho=0 phai = 800, got %s", zero.StringFixed(4))
	}
	one, _ := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetSumDiscount, dec4("1.000000"))
	if !one.IsZero() {
		t.Fatalf("rho=1 phai = 0, got %s", one)
	}
}

func TestOffset_RejectsInvalid(t *testing.T) {
	if _, err := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetSumDiscount, dec4("1.500000")); err == nil {
		t.Fatalf("rho 1.5 phai tu choi")
	}
	if _, err := OffsetRequiredMargin(dec4("-1"), dec4("300.0000"), entity.SpreadOffsetMaxLeg, dec4("0.250000")); err == nil {
		t.Fatalf("margin am phai tu choi")
	}
	if _, err := OffsetRequiredMargin(dec4("500.0000"), dec4("300.0000"), entity.SpreadOffsetMethod("BOGUS"), dec4("0.250000")); err == nil {
		t.Fatalf("method la phai tu choi")
	}
}

func TestOffset_KhongAm(t *testing.T) {
	// Trong moi truong hop hop le, ket qua khong bao gio am.
	for _, m := range []entity.SpreadOffsetMethod{entity.SpreadOffsetMaxLeg, entity.SpreadOffsetSumDiscount} {
		for _, rho := range []string{"0", "0.250000", "0.500000", "1.000000"} {
			got, err := OffsetRequiredMargin(dec4("120.0000"), dec4("45.0000"), m, dec4(rho))
			if err != nil {
				t.Fatalf("err %s/%s: %v", m, rho, err)
			}
			if got.IsNegative() {
				t.Fatalf("ket qua am: %s/%s = %s", m, rho, got)
			}
		}
	}
}
