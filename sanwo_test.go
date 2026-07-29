package sanwo

import (
	"strings"
	"testing"
)

func TestNewValidConfig(t *testing.T) {
	s, err := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s == nil {
		t.Fatal("expected non-nil Sanwo instance")
	}
	cfg := s.GetConfig()
	if cfg["provider"] != "paystack" {
		t.Errorf("expected provider paystack, got %v", cfg["provider"])
	}
	if cfg["currency"] != "NGN" {
		t.Errorf("expected default currency NGN, got %v", cfg["currency"])
	}
}

func TestNewEmptyPublicKeyError(t *testing.T) {
	_, err := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "",
	})
	if err == nil {
		t.Fatal("expected error for empty public key")
	}
	if !strings.Contains(err.Error(), "public_key is required") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewUnknownProviderError(t *testing.T) {
	_, err := New(Config{
		Provider:  "stripe",
		PublicKey: "pk_test_xxx",
	})
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if !strings.Contains(err.Error(), "unknown provider") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewCustomProviderWithoutTemplateError(t *testing.T) {
	_, err := New(Config{
		Provider:  ProviderCustom,
		PublicKey: "pk_test_xxx",
	})
	if err == nil {
		t.Fatal("expected error for custom provider without template")
	}
	if !strings.Contains(err.Error(), "template") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewCustomProviderWithTemplate(t *testing.T) {
	s, err := New(Config{
		Provider:  ProviderCustom,
		PublicKey: "pk_test_xxx",
		Template:  "<form>custom</form>",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	cfg := s.GetConfig()
	if cfg["template"] != "<form>custom</form>" {
		t.Errorf("expected template in config, got %v", cfg["template"])
	}
}

func TestNewCustomProviderWithTemplateURL(t *testing.T) {
	s, err := New(Config{
		Provider:    ProviderCustom,
		PublicKey:   "pk_test_xxx",
		TemplateURL: "https://example.com/template.html",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	cfg := s.GetConfig()
	if cfg["template_url"] != "https://example.com/template.html" {
		t.Errorf("expected template_url in config, got %v", cfg["template_url"])
	}
}

func TestRenderScriptContainsCDN(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html := string(s.RenderScript())
	if !strings.Contains(html, "cdn.jsdelivr.net/npm/@sanwohq/embed/dist/sanwo.global.js") {
		t.Error("RenderScript output does not contain CDN URL")
	}
	if !strings.Contains(html, "<script") {
		t.Error("RenderScript output does not contain <script tag")
	}
}

func TestRenderCheckoutContainsButtonAndCreate(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount: 50000,
		Email:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if !strings.Contains(out, "<button") {
		t.Error("expected <button in output")
	}
	if !strings.Contains(out, "Sanwo.create(") {
		t.Error("expected Sanwo.create( in output")
	}
	if !strings.Contains(out, ".checkout(") {
		t.Error("expected .checkout( in output")
	}
	if !strings.Contains(out, "Pay Now") {
		t.Error("expected default button text 'Pay Now'")
	}
	if !strings.Contains(out, `"paystack"`) {
		t.Error("expected provider paystack in config JSON")
	}
	if !strings.Contains(out, `"pk_test_xxx"`) {
		t.Error("expected public key in config JSON")
	}
}

func TestRenderCheckoutInvalidAmount(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	_, err := s.RenderCheckout(CheckoutOptions{
		Amount: 0,
		Email:  "user@example.com",
	})
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestRenderCheckoutInvalidEmail(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	_, err := s.RenderCheckout(CheckoutOptions{
		Amount: 5000,
		Email:  "invalid",
	})
	if err == nil {
		t.Fatal("expected error for invalid email")
	}
}

func TestRenderCheckoutCustomButtonText(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount:     50000,
		Email:      "user@example.com",
		ButtonText: "Buy Now",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(string(html), "Buy Now") {
		t.Error("expected custom button text 'Buy Now'")
	}
}

func TestRenderCheckoutWithCallback(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount:   50000,
		Email:    "user@example.com",
		Callback: "onPaymentDone",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(string(html), "onPaymentDone") {
		t.Error("expected callback function name in output")
	}
}

func TestRenderCheckoutWithCustomProvider(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderCustom,
		PublicKey: "pk_test_xxx",
		Template:  "<form>my form</form>",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount: 50000,
		Email:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if !strings.Contains(out, `"template"`) {
		t.Error("expected template key in Sanwo.create config for custom provider")
	}
	if !strings.Contains(out, `"custom"`) {
		t.Error("expected custom provider in config")
	}
}

func TestRenderCheckoutAutoReference(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount: 50000,
		Email:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(string(html), `"reference":"sanwo_`) {
		t.Error("expected auto-generated reference starting with sanwo_")
	}
}

func TestRenderCheckoutCustomReference(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount:    50000,
		Email:     "user@example.com",
		Reference: "my-ref-123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(string(html), `"my-ref-123"`) {
		t.Error("expected custom reference in output")
	}
}

func TestRenderCustomAmountBasic(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCustomAmount(CustomAmountOptions{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if !strings.Contains(out, `type="number"`) {
		t.Error("expected amount input")
	}
	if !strings.Contains(out, `type="email"`) {
		t.Error("expected email input when no email provided")
	}
	if !strings.Contains(out, "Sanwo.create(") {
		t.Error("expected Sanwo.create( in output")
	}
}

func TestRenderCustomAmountWithEmail(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCustomAmount(CustomAmountOptions{
		Email: "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if strings.Contains(out, `type="email"`) {
		t.Error("should NOT render email input when email is provided")
	}
}

func TestRenderCustomAmountMinMax(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html, err := s.RenderCustomAmount(CustomAmountOptions{
		MinAmount: 10000,
		MaxAmount: 500000,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if !strings.Contains(out, "Minimum amount") {
		t.Error("expected min amount validation")
	}
	if !strings.Contains(out, "Maximum amount") {
		t.Error("expected max amount validation")
	}
}

func TestGetConfigExcludesTemplateWhenNotSet(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	cfg := s.GetConfig()
	if _, ok := cfg["template"]; ok {
		t.Error("template should not be present when not set")
	}
	if _, ok := cfg["template_url"]; ok {
		t.Error("template_url should not be present when not set")
	}
}

func TestRenderCheckoutDebugMode(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
		Debug:     true,
	})
	html, err := s.RenderCheckout(CheckoutOptions{
		Amount: 50000,
		Email:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	out := string(html)
	if !strings.Contains(out, "if (true) console.log") {
		t.Error("expected debug console.log with true flag")
	}
}

func TestRenderCheckoutUniqueButtonIDs(t *testing.T) {
	s, _ := New(Config{
		Provider:  ProviderPaystack,
		PublicKey: "pk_test_xxx",
	})
	html1, _ := s.RenderCheckout(CheckoutOptions{Amount: 1000, Email: "a@b.com"})
	html2, _ := s.RenderCheckout(CheckoutOptions{Amount: 1000, Email: "a@b.com"})
	// Button IDs should be different (random suffix).
	if string(html1) == string(html2) {
		t.Error("expected different button IDs for separate renders")
	}
}
