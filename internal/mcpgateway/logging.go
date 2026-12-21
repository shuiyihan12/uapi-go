package mcpgateway

import (
	"bytes"
	"encoding/json"
	"strings"
)

var logFieldNormalizer = strings.NewReplacer("_", "", "-", "")

// redactedJSON retains the request/response structure in logs. Credentials,
// payment and traveler contact details are masked only in the log copy.
func redactedJSON(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	var value any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&value); err != nil {
		return "<invalid JSON>"
	}
	redact(value)
	data, err := json.Marshal(value)
	if err != nil {
		return "<unserializable JSON>"
	}
	return string(data)
}

func redact(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			normalized := strings.ToLower(logFieldNormalizer.Replace(key))
			switch normalized {
			case "authorization", "xuapiauthorization", "apikey", "tokenid", "hosttoken", "terminalsessioninfo",
				"creditcard", "creditcardauth", "creditcardnumber", "debitcard", "paymentcard", "formofpayment", "cardnumber", "cvv", "cvc", "approvalcode",
				"accountnumber", "arcpassword", "bsppassword", "agencybillingpassword",
				"bookingtravelername", "travelername", "reservationname", "phonenumber", "email", "emailid", "confirmationemail", "billingaddress", "address", "dob":
				v[key] = "***"
			default:
				redact(child)
			}
		}
	case []any:
		for _, child := range v {
			redact(child)
		}
	}
}
