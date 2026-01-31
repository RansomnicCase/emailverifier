package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// CORS middleware
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next(w, r)
	}
}

// EmailVerificationResult contains all validation results
type EmailVerificationResult struct {
	Email           string    `json:"email"`
	IsValidFormat   bool      `json:"is_valid_format"`
	IsDisposable    bool      `json:"is_disposable"`
	Domain          string    `json:"domain"`
	HasMXRecord     bool      `json:"has_mx_record"`
	IsDeliverable   bool      `json:"is_deliverable"`
	Error           string    `json:"error,omitempty"`
	CheckedAt       time.Time `json:"checked_at"`
}

// VerifyRequest represents the incoming request
type VerifyRequest struct {
	Email string `json:"email"`
}

// EmailVerifier handles email validation
type EmailVerifier struct {
	disposableDomains map[string]bool
	timeout           time.Duration
}

func NewEmailVerifier() *EmailVerifier {
	return &EmailVerifier{
		disposableDomains: getDisposableDomains(),
		timeout:           10 * time.Second,
	}
}

func (v *EmailVerifier) Verify(email string) EmailVerificationResult {
	result := EmailVerificationResult{
		Email:     email,
		CheckedAt: time.Now(),
	}

	if !v.isValidFormat(email) {
		result.Error = "Invalid email format"
		return result
	}
	result.IsValidFormat = true

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		result.Error = "Invalid email structure"
		return result
	}
	domain := strings.ToLower(parts[1])
	result.Domain = domain

	result.IsDisposable = v.isDisposable(domain)

	mxRecords, err := v.checkMX(domain)
	if err != nil {
		result.Error = fmt.Sprintf("MX lookup failed: %v", err)
		return result
	}
	result.HasMXRecord = len(mxRecords) > 0

	return result
}

func (v *EmailVerifier) isValidFormat(email string) bool {
	const emailRegex = `^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`
	
	if len(email) > 254 {
		return false
	}
	
	re := regexp.MustCompile(emailRegex)
	return re.MatchString(email)
}

func (v *EmailVerifier) isDisposable(domain string) bool {
	return v.disposableDomains[domain]
}

func (v *EmailVerifier) checkMX(domain string) ([]*net.MX, error) {
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: v.timeout,
			}
			return d.DialContext(ctx, network, address)
		},
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), v.timeout)
	defer cancel()
	
	return r.LookupMX(ctx, domain)
}

// getDisposableDomains returns common disposable email domains (no duplicates)
func getDisposableDomains() map[string]bool {
	return map[string]bool{
		"10minutemail.com": true,
		"guerrillamail.com": true,
		"mailinator.com": true,
		"tempmail.com": true,
		"throwawaymail.com": true,
		"yopmail.com": true,
		"fakeinbox.com": true,
		"sharklasers.com": true,
		"getairmail.com": true,
		"tempinbox.com": true,
		"mailnesia.com": true,
		"mailcatch.com": true,
		"dispostable.com": true,
		"tempmailaddress.com": true,
		"burnermail.io": true,
		"temp-mail.org": true,
		"guerrillamail.net": true,
		"guerrillamail.org": true,
		"guerrillamail.de": true,
		"grr.la": true,
		"guerrillamail.biz": true,
		"guerrillamailblock.com": true,
		"pokemail.net": true,
		"spam4.me": true,
		"trbvm.com": true,
		"maildrop.cc": true,
		"harakirimail.com": true,
		"mailsucker.net": true,
		"mail-temp.com": true,
		"fake-email.pp.ua": true,
		"mailforspam.com": true,
		"mailfake.ninja": true,
		"getnada.com": true,
		"inboxkitten.com": true,
		"tempail.com": true,
		"tmpmail.org": true,
		"emailfake.com": true,
		"tempmailbox.us": true,
		"mailpoof.com": true,
		"tempm.com": true,
		"tmpbox.net": true,
		"moakt.com": true,
		"tempmails.net": true,
		"tempmailo.com": true,
		"temporarymail.net": true,
		"tempmailinbox.com": true,
		"tempmailplus.com": true,
		"tempmail.ninja": true,
		"tempmail.dev": true,
		"tempmail.wiki": true,
		"tempmailo.org": true,
		"temp-mail.io": true,
		"tempmailer.net": true,
		"tempmail.us": true,
		"tempmail.co": true,
		"tempmail.net": true,
		"tempmail.org": true,
		"tempmail.info": true,
		"tempmail.biz": true,
		"tempmail.pro": true,
		"tempmail.tk": true,
		"tempmail.ml": true,
		"tempmail.ga": true,
		"tempmail.cf": true,
		"tempmail.gq": true,
		"tempmail.nu": true,
		"tempmail.se": true,
		"tempmail.dk": true,
		"tempmail.no": true,
		"tempmail.fi": true,
		"tempmail.pl": true,
		"tempmail.de": true,
		"tempmail.fr": true,
		"tempmail.es": true,
		"tempmail.it": true,
		"tempmail.pt": true,
		"tempmail.nl": true,
		"tempmail.be": true,
		"tempmail.at": true,
		"tempmail.ch": true,
		"tempmail.ie": true,
		"tempmail.uk": true,
		"tempmail.ca": true,
		"tempmail.au": true,
		"tempmail.nz": true,
		"tempmail.za": true,
		"tempmail.jp": true,
		"tempmail.cn": true,
		"tempmail.in": true,
		"tempmail.ru": true,
		"tempmail.br": true,
		"tempmail.mx": true,
		"tempmail.ar": true,
		"tempmail.cl": true,
		"tempmail.pe": true,
		"tempmail.ve": true,
		"tempmail.ec": true,
		"tempmail.uy": true,
		"tempmail.py": true,
		"tempmail.bo": true,
	}
}

// HTTP Handler
func verifyHandler(verifier *EmailVerifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req VerifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if req.Email == "" {
			http.Error(w, "Email required", http.StatusBadRequest)
			return
		}

		result := verifier.Verify(req.Email)
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func main() {
	verifier := NewEmailVerifier()

	// API endpoint
	http.HandleFunc("/api/verify", enableCORS(verifyHandler(verifier)))
	
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	port := ":8080"
	fmt.Printf("Server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
