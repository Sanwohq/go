package sanwo

// Provider constants identify supported payment providers.
const (
	ProviderPaystack    = "paystack"
	ProviderFlutterwave = "flutterwave"
	ProviderRazorpay    = "razorpay"
	ProviderMonnify     = "monnify"
	ProviderInterswitch = "interswitch"
	ProviderCustom      = "custom"
)

// ValidProviders lists all recognised provider identifiers.
var ValidProviders = []string{
	ProviderPaystack,
	ProviderFlutterwave,
	ProviderRazorpay,
	ProviderMonnify,
	ProviderInterswitch,
	ProviderCustom,
}
