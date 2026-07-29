// Package sanwo provides a server-side HTML generator for Sanwo payment
// checkouts.  It does NOT make HTTP requests — it produces HTML and inline
// JavaScript that loads the Sanwo embed script from the CDN and calls
// Sanwo.create() / .checkout() in the browser.
package sanwo

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
)

const cdnURL = "https://cdn.jsdelivr.net/npm/@sanwohq/embed/dist/sanwo.global.js"

// Config holds the initialisation parameters for a Sanwo instance.
type Config struct {
	Provider    string // One of the Provider* constants.
	PublicKey   string // Your provider's public / publishable key.
	Currency    string // ISO 4217 currency code (default "NGN").
	Debug       bool   // When true, the embed script logs to the browser console.
	TemplateURL string // URL to a custom payment template (custom provider).
	Template    string // Inline HTML template string (custom provider).
}

// CheckoutOptions configures a single checkout button.
// All amounts are in minor units (kobo / cents).
type CheckoutOptions struct {
	Amount      int    // Amount in minor units (required).
	Email       string // Customer email (required).
	Description string // Human-readable payment description.
	Reference   string // Unique transaction reference (auto-generated if empty).
	Currency    string // Override the instance default currency.
	ButtonText  string // Button label (default "Pay Now").
	ButtonClass string // CSS class(es) for the button (default "sanwo-button").
	FirstName   string // Customer first name.
	LastName    string // Customer last name.
	Phone       string // Customer phone number.
	Callback    string // Name of a global JS function to call on completion.
}

// CustomAmountOptions configures a custom-amount checkout widget.
type CustomAmountOptions struct {
	Email       string // Customer email; if empty an input is rendered.
	Currency    string // Override the instance default currency.
	ButtonText  string // Button label (default "Pay Now").
	Placeholder string // Placeholder for the amount input (default "Enter amount").
	MinAmount   int    // Minimum amount in minor units (0 = no minimum).
	MaxAmount   int    // Maximum amount in minor units (0 = no maximum).
	Description string // Human-readable payment description.
	FirstName   string // Customer first name.
	LastName    string // Customer last name.
	Phone       string // Customer phone number.
	Callback    string // Name of a global JS function to call on completion.
}

// Sanwo is the main payment client.  Use New to create one.
type Sanwo struct {
	provider    string
	publicKey   string
	currency    string
	debug       bool
	templateURL string
	tmpl        string
}

// New creates a new Sanwo instance.  It returns an error if the
// configuration is invalid (missing public key, custom provider without
// template, or unknown provider).
func New(cfg Config) (*Sanwo, error) {
	if cfg.PublicKey == "" {
		return nil, fmt.Errorf("sanwo: public_key is required")
	}

	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if !isValidProvider(provider) {
		return nil, fmt.Errorf("sanwo: unknown provider %q; valid providers: %s",
			cfg.Provider, strings.Join(ValidProviders, ", "))
	}

	if provider == ProviderCustom && cfg.Template == "" && cfg.TemplateURL == "" {
		return nil, fmt.Errorf("sanwo: custom provider requires a template or template_url")
	}

	currency := cfg.Currency
	if currency == "" {
		currency = "NGN"
	}

	return &Sanwo{
		provider:    provider,
		publicKey:   cfg.PublicKey,
		currency:    currency,
		debug:       cfg.Debug,
		templateURL: cfg.TemplateURL,
		tmpl:        cfg.Template,
	}, nil
}

// GetConfig returns the current configuration as a map.
func (s *Sanwo) GetConfig() map[string]interface{} {
	cfg := map[string]interface{}{
		"provider":   s.provider,
		"public_key": s.publicKey,
		"currency":   s.currency,
		"debug":      s.debug,
		"script_url": cdnURL,
	}
	if s.templateURL != "" {
		cfg["template_url"] = s.templateURL
	}
	if s.tmpl != "" {
		cfg["template"] = s.tmpl
	}
	return cfg
}

// RenderScript returns a <script> tag that loads the Sanwo embed script
// from the CDN.
func (s *Sanwo) RenderScript() template.HTML {
	return template.HTML(fmt.Sprintf(`<script src="%s"></script>`, template.HTMLEscapeString(cdnURL)))
}

// RenderCheckout returns a <button> plus inline <script> that initiates a
// Sanwo checkout when the button is clicked.
func (s *Sanwo) RenderCheckout(opts CheckoutOptions) (template.HTML, error) {
	if opts.Amount <= 0 {
		return "", fmt.Errorf("sanwo: amount must be a positive integer (in minor units)")
	}
	if opts.Email == "" || !strings.Contains(opts.Email, "@") {
		return "", fmt.Errorf("sanwo: a valid email address is required")
	}

	btnID := fmt.Sprintf("sanwo-btn-%s", randomHex(8))
	ref := opts.Reference
	if ref == "" {
		ref = fmt.Sprintf("sanwo_%s", randomHex(16))
	}
	cur := opts.Currency
	if cur == "" {
		cur = s.currency
	}
	btnText := opts.ButtonText
	if btnText == "" {
		btnText = "Pay Now"
	}
	btnClass := opts.ButtonClass
	if btnClass == "" {
		btnClass = "sanwo-button"
	}

	// Build customer object.
	customer := map[string]string{"email": opts.Email}
	if opts.FirstName != "" {
		customer["firstName"] = opts.FirstName
	}
	if opts.LastName != "" {
		customer["lastName"] = opts.LastName
	}
	if opts.Phone != "" {
		customer["phone"] = opts.Phone
	}

	// Build checkout options for JS.
	checkoutOpts := map[string]interface{}{
		"amount":    opts.Amount,
		"currency":  cur,
		"reference": ref,
		"customer":  customer,
	}
	if opts.Description != "" {
		checkoutOpts["description"] = opts.Description
	}

	configJSON, err := json.Marshal(s.buildCreateConfig())
	if err != nil {
		return "", fmt.Errorf("sanwo: failed to marshal config: %w", err)
	}
	optsJSON, err := json.Marshal(checkoutOpts)
	if err != nil {
		return "", fmt.Errorf("sanwo: failed to marshal checkout options: %w", err)
	}

	debugFlag := boolJS(s.debug)

	callbackJS := ""
	if opts.Callback != "" {
		cb := template.JSEscapeString(opts.Callback)
		callbackJS = fmt.Sprintf(
			"if (typeof window['%s'] === 'function') { window['%s'](result); }",
			cb, cb,
		)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<button type="button" class="%s" id="%s">%s</button>`+"\n",
		template.HTMLEscapeString(btnClass),
		btnID,
		template.HTMLEscapeString(btnText),
	)
	fmt.Fprintf(&b, "<script>\n")
	fmt.Fprintf(&b, "(function() {\n")
	fmt.Fprintf(&b, "  var btn = document.getElementById('%s');\n", btnID)
	fmt.Fprintf(&b, "  btn.addEventListener('click', function() {\n")
	fmt.Fprintf(&b, "    if (btn.disabled) return;\n")
	fmt.Fprintf(&b, "    btn.disabled = true;\n")
	fmt.Fprintf(&b, "    var sanwo = Sanwo.create(%s);\n", configJSON)
	fmt.Fprintf(&b, "    if (%s) console.log('[Sanwo] Starting checkout', %s);\n", debugFlag, optsJSON)
	fmt.Fprintf(&b, "    sanwo.checkout(%s).then(function(result) {\n", optsJSON)
	fmt.Fprintf(&b, "      btn.disabled = false;\n")
	fmt.Fprintf(&b, "      if (%s) console.log('[Sanwo] Result', result);\n", debugFlag)
	fmt.Fprintf(&b, "      %s\n", callbackJS)
	fmt.Fprintf(&b, "    }).catch(function(err) {\n")
	fmt.Fprintf(&b, "      btn.disabled = false;\n")
	fmt.Fprintf(&b, "      console.error('[Sanwo] Checkout error:', err);\n")
	fmt.Fprintf(&b, "    });\n")
	fmt.Fprintf(&b, "  });\n")
	fmt.Fprintf(&b, "})();\n")
	fmt.Fprintf(&b, "</script>")

	return template.HTML(b.String()), nil
}

// RenderCustomAmount returns an amount input (and optional email input) plus
// a pay button with inline script.  The amount is entered in major units and
// converted to minor units before checkout.
func (s *Sanwo) RenderCustomAmount(opts CustomAmountOptions) (template.HTML, error) {
	cur := opts.Currency
	if cur == "" {
		cur = s.currency
	}
	btnText := opts.ButtonText
	if btnText == "" {
		btnText = "Pay Now"
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Enter amount"
	}

	widgetID := fmt.Sprintf("sanwo-custom-%s", randomHex(8))

	configJSON, err := json.Marshal(s.buildCreateConfig())
	if err != nil {
		return "", fmt.Errorf("sanwo: failed to marshal config: %w", err)
	}
	curJSON, err := json.Marshal(cur)
	if err != nil {
		return "", fmt.Errorf("sanwo: failed to marshal currency: %w", err)
	}

	debugFlag := boolJS(s.debug)

	// Build customer JS expression.
	var customerJS string
	if opts.Email != "" || opts.FirstName != "" || opts.LastName != "" || opts.Phone != "" {
		parts := []string{}
		if opts.Email != "" {
			emailJSON, _ := json.Marshal(opts.Email)
			parts = append(parts, fmt.Sprintf("email: %s", emailJSON))
		} else {
			parts = append(parts, "email: emailInput.value")
		}
		if opts.FirstName != "" {
			fnJSON, _ := json.Marshal(opts.FirstName)
			parts = append(parts, fmt.Sprintf("firstName: %s", fnJSON))
		}
		if opts.LastName != "" {
			lnJSON, _ := json.Marshal(opts.LastName)
			parts = append(parts, fmt.Sprintf("lastName: %s", lnJSON))
		}
		if opts.Phone != "" {
			phJSON, _ := json.Marshal(opts.Phone)
			parts = append(parts, fmt.Sprintf("phone: %s", phJSON))
		}
		customerJS = "{ " + strings.Join(parts, ", ") + " }"
	} else {
		customerJS = "{ email: emailInput.value }"
	}

	callbackJS := ""
	if opts.Callback != "" {
		cb := template.JSEscapeString(opts.Callback)
		callbackJS = fmt.Sprintf(
			"if (typeof window['%s'] === 'function') { window['%s'](result); }",
			cb, cb,
		)
	}

	var b strings.Builder

	// Container div.
	fmt.Fprintf(&b, `<div id="%s">`, widgetID)

	// Email input (only when no email provided).
	if opts.Email == "" {
		fmt.Fprintf(&b, "\n"+`  <input type="email" id="%s-email" placeholder="Email address" required `+
			`style="display:block;margin-bottom:8px;padding:8px;width:100%%;box-sizing:border-box;" />`,
			widgetID)
	}

	// Amount input.
	fmt.Fprintf(&b, "\n"+`  <input type="number" id="%s-amount" placeholder="%s" step="0.01" min="0" required `+
		`style="display:block;margin-bottom:8px;padding:8px;width:100%%;box-sizing:border-box;" />`,
		widgetID, template.HTMLEscapeString(placeholder))

	// Button.
	fmt.Fprintf(&b, "\n"+`  <button type="button" id="%s-btn" class="sanwo-button">%s</button>`,
		widgetID, template.HTMLEscapeString(btnText))

	fmt.Fprintf(&b, "\n</div>\n")

	// Script.
	fmt.Fprintf(&b, "<script>\n")
	fmt.Fprintf(&b, "(function() {\n")
	fmt.Fprintf(&b, "  var btn = document.getElementById('%s-btn');\n", widgetID)
	fmt.Fprintf(&b, "  var amountInput = document.getElementById('%s-amount');\n", widgetID)
	if opts.Email == "" {
		fmt.Fprintf(&b, "  var emailInput = document.getElementById('%s-email');\n", widgetID)
	}
	fmt.Fprintf(&b, "  btn.addEventListener('click', function() {\n")
	fmt.Fprintf(&b, "    var amountMajor = parseFloat(amountInput.value);\n")
	fmt.Fprintf(&b, "    if (isNaN(amountMajor) || amountMajor <= 0) { alert('Please enter a valid amount.'); return; }\n")
	fmt.Fprintf(&b, "    var amountMinor = Math.round(amountMajor * 100);\n")

	if opts.MinAmount > 0 {
		minMajor := float64(opts.MinAmount) / 100.0
		fmt.Fprintf(&b, "    if (amountMinor < %d) { alert('Minimum amount is %.2f'); return; }\n",
			opts.MinAmount, minMajor)
	}
	if opts.MaxAmount > 0 {
		maxMajor := float64(opts.MaxAmount) / 100.0
		fmt.Fprintf(&b, "    if (amountMinor > %d) { alert('Maximum amount is %.2f'); return; }\n",
			opts.MaxAmount, maxMajor)
	}

	fmt.Fprintf(&b, "    btn.disabled = true;\n")
	fmt.Fprintf(&b, "    var sanwo = Sanwo.create(%s);\n", configJSON)
	fmt.Fprintf(&b, "    var opts = {\n")
	fmt.Fprintf(&b, "      amount: amountMinor,\n")
	fmt.Fprintf(&b, "      currency: %s,\n", curJSON)
	fmt.Fprintf(&b, "      customer: %s\n", customerJS)
	fmt.Fprintf(&b, "    };\n")

	if opts.Description != "" {
		descJSON, _ := json.Marshal(opts.Description)
		fmt.Fprintf(&b, "    opts.description = %s;\n", descJSON)
	}

	fmt.Fprintf(&b, "    if (%s) console.log('[Sanwo] Starting checkout', opts);\n", debugFlag)
	fmt.Fprintf(&b, "    sanwo.checkout(opts).then(function(result) {\n")
	fmt.Fprintf(&b, "      btn.disabled = false;\n")
	fmt.Fprintf(&b, "      if (%s) console.log('[Sanwo] Result', result);\n", debugFlag)
	fmt.Fprintf(&b, "      %s\n", callbackJS)
	fmt.Fprintf(&b, "    }).catch(function(err) {\n")
	fmt.Fprintf(&b, "      btn.disabled = false;\n")
	fmt.Fprintf(&b, "      console.error('[Sanwo] Checkout error:', err);\n")
	fmt.Fprintf(&b, "    });\n")
	fmt.Fprintf(&b, "  });\n")
	fmt.Fprintf(&b, "})();\n")
	fmt.Fprintf(&b, "</script>")

	return template.HTML(b.String()), nil
}

// buildCreateConfig returns the JS config object for Sanwo.create().
func (s *Sanwo) buildCreateConfig() map[string]interface{} {
	cfg := map[string]interface{}{
		"provider":  s.provider,
		"publicKey": s.publicKey,
	}
	if s.templateURL != "" {
		cfg["templateUrl"] = s.templateURL
	}
	if s.tmpl != "" {
		cfg["template"] = s.tmpl
	}
	return cfg
}

// randomHex returns n random bytes encoded as a hex string (2*n characters).
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("sanwo: crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b)
}

// boolJS returns the JavaScript literal "true" or "false".
func boolJS(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// isValidProvider checks whether the given provider string is known.
func isValidProvider(p string) bool {
	for _, v := range ValidProviders {
		if v == p {
			return true
		}
	}
	return false
}
