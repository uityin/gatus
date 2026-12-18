package endpoint

import (
	"slices"
	"time"

	"github.com/TwiN/gatus/v5/client"
)

// Result of the evaluation of an Endpoint
type Result struct {
	// HTTPStatus is the HTTP response status code
	HTTPStatus int `json:"status,omitempty"`

	// DNSRCode is the response code of a DNS query in a human-readable format
	//
	// Possible values: NOERROR, FORMERR, SERVFAIL, NXDOMAIN, NOTIMP, REFUSED
	DNSRCode string `json:"-"`

	// Hostname extracted from Endpoint.URL
	Hostname string `json:"hostname,omitempty"`

	// IP resolved from the Endpoint URL
	IP string `json:"-"`

	// Connected whether a connection to the host was established successfully
	Connected bool `json:"-"`

	// Duration time that the request took
	Duration time.Duration `json:"duration"`

	// Errors encountered during the evaluation of the Endpoint's health
	Errors []string `json:"errors,omitempty"`

	// ConditionResults are the results of each of the Endpoint's Condition
	ConditionResults []*ConditionResult `json:"conditionResults,omitempty"`

	// PacketLoss is the percentage (0-100) of probes that failed when client.count > 1 (TCP/UDP/ICMP, and failed requests for HTTP)
	// nil when the endpoint was not probed multiple times
	PacketLoss *float64 `json:"packetLoss,omitempty"`

	// MinDuration and MaxDuration are the fastest and slowest successful probes when client.count > 1
	MinDuration time.Duration `json:"minDuration,omitempty"`
	MaxDuration time.Duration `json:"maxDuration,omitempty"`

	// Success whether the result signifies a success or not
	Success bool `json:"success"`

	// Timestamp when the request was sent
	Timestamp time.Time `json:"timestamp"`

	// CertificateExpiration is the duration before the certificate expires
	CertificateExpiration time.Duration `json:"-"`

	// DomainExpiration is the duration before the domain expires
	DomainExpiration time.Duration `json:"-"`

	// Body is the response body
	//
	// Note that this field is not persisted in the storage.
	// It is used for health evaluation as well as debugging purposes.
	Body []byte `json:"-"`

	///////////////////////////////////////////////////////////////////////
	// Below is used only for the UI and is not persisted in the storage //
	///////////////////////////////////////////////////////////////////////
	port string `yaml:"-"` // used for endpoints[].ui.hide-port

	///////////////////////////////////
	// BELOW IS ONLY USED FOR SUITES //
	///////////////////////////////////
	// Name of the endpoint (ONLY USED FOR SUITES)
	// Group is not needed because it's inherited from the suite
	Name string `json:"name,omitempty"`
}

// AddError adds an error to the result's list of errors.
// It also ensures that there are no duplicates.
func (r *Result) AddError(error string) {
	if !slices.Contains(r.Errors, error) {
		r.Errors = append(r.Errors, error+"")
	}
}

// GetPacketLoss returns the packet loss percentage, or 0 if it was not measured
func (r *Result) GetPacketLoss() float64 {
	if r.PacketLoss == nil {
		return 0
	}
	return *r.PacketLoss
}

func (r *Result) applyProbeStats(stats client.ProbeStats) {
	r.Connected = stats.Connected
	r.Body = stats.Body
	r.Duration = stats.Avg
	r.MinDuration = stats.Min
	r.MaxDuration = stats.Max
	loss := stats.PacketLoss
	r.PacketLoss = &loss
}
