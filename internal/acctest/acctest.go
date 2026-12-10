package acctest

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	ProviderName = "opnsense"
)

var (
	ProtoV6ProviderFactories map[string]func() (tfprotov6.ProviderServer, error) = protoV6ProviderFactoriesInit(context.Background(), ProviderName)
)

func protoV6ProviderFactoriesInit(ctx context.Context, providerNames ...string) map[string]func() (tfprotov6.ProviderServer, error) {
	factories := make(map[string]func() (tfprotov6.ProviderServer, error))

	for _, name := range providerNames {
		if name == ProviderName {
			serverFactory, _, err := provider.ProtoV6ProviderServerFactory(ctx)
			if err != nil {
				log.Fatal(err)
			}
			factories[name] = func() (tfprotov6.ProviderServer, error) {
				return serverFactory(), nil
			}
		}
	}

	return factories
}

func AccPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	if v := os.Getenv("OPNSENSE_URI"); v == "" {
		t.Fatal("OPNSENSE_URI must be set for acceptance tests")
	}
	if v := os.Getenv("OPNSENSE_API_KEY"); v == "" {
		t.Fatal("OPNSENSE_API_KEY must be set for acceptance tests")
	}
	if v := os.Getenv("OPNSENSE_API_SECRET"); v == "" {
		t.Fatal("OPNSENSE_API_SECRET must be set for acceptance tests")
	}
}

// DomainOverridePreCheck skips the test unless OPNSENSE_TEST_DOMAIN_OVERRIDE=1.
// The addDomainOverride endpoint was removed in OPNsense 25+ and returns an empty
// body on newer versions. Set this variable only on OPNsense 24.x or earlier.
func DomainOverridePreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if os.Getenv("OPNSENSE_TEST_DOMAIN_OVERRIDE") != "1" {
		t.Skip("OPNSENSE_TEST_DOMAIN_OVERRIDE=1 required: addDomainOverride endpoint removed in OPNsense 25+")
	}
}

// KeaDhcpv6PreCheck skips the test unless OPNSENSE_KEA_DHCPV6_IFACE is set to a
// valid interface name (e.g. "wan"). When set, it configures that interface in the
// Kea DHCPv6 general settings before the test runs and resets it to empty on cleanup.
func KeaDhcpv6PreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)

	iface := os.Getenv("OPNSENSE_KEA_DHCPV6_IFACE")
	if iface == "" {
		t.Skip("OPNSENSE_KEA_DHCPV6_IFACE must be set to a valid interface (e.g. 'wan') for Kea DHCPv6 tests")
	}

	uri := os.Getenv("OPNSENSE_URI")
	key := os.Getenv("OPNSENSE_API_KEY")
	secret := os.Getenv("OPNSENSE_API_SECRET")

	if err := setKeaDhcpv6Interface(t, uri, key, secret, iface); err != nil {
		t.Fatalf("KeaDhcpv6PreCheck: failed to configure interface %q: %s", iface, err)
	}

	t.Cleanup(func() {
		if err := setKeaDhcpv6Interface(t, uri, key, secret, ""); err != nil {
			t.Logf("KeaDhcpv6PreCheck cleanup: failed to reset interface: %s", err)
		}
	})
}

func setKeaDhcpv6Interface(t *testing.T, uri, key, secret, iface string) error {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"dhcpv6": map[string]any{
			"general": map[string]any{
				"interfaces": iface,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, uri+"/api/kea/dhcpv6/set", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(key+":"+secret)))

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
	}
	client := &http.Client{Transport: tr}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var result struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if result.Result != "saved" {
		return fmt.Errorf("unexpected result: %q", result.Result)
	}
	return nil
}

func EndpointPreCheck(t *testing.T, endpoint, requirement string) {
	t.Helper()
	AccPreCheck(t)

	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api"+endpoint, nil)
	if err != nil {
		t.Fatalf("EndpointPreCheck: new request: %v", err)
	}
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(os.Getenv("OPNSENSE_API_KEY")+":"+os.Getenv("OPNSENSE_API_SECRET"))))

	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
	}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("EndpointPreCheck: %s: %v", endpoint, err)
	}
	resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		t.Skipf("%s not available (HTTP 404): %s", endpoint, requirement)
	}
}

func InterfacePreCheck(t *testing.T, ifname string) {
	t.Helper()
	AccPreCheck(t)

	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api/interfaces/assignment/get_item/"+ifname, nil)
	if err != nil {
		t.Fatalf("InterfacePreCheck: new request: %v", err)
	}
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(os.Getenv("OPNSENSE_API_KEY")+":"+os.Getenv("OPNSENSE_API_SECRET"))))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
		ForceAttemptHTTP2: true,
	}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("InterfacePreCheck: %v", err)
	}
	defer resp.Body.Close()

	var body struct {
		Interface struct {
			Identifier string `json:"identifier"`
		} `json:"interface"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&body) != nil || body.Interface.Identifier != ifname {
		t.Skipf("interface %s is not assigned on this firewall; this test needs a spare interface it can safely reconfigure", ifname)
	}
}

// getModel returns the response of a get endpoint, keyed by monad and field, or skips the test.
func getModel(t *testing.T, endpoint string) map[string]map[string]json.RawMessage {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api"+endpoint, nil)
	if err != nil {
		t.Fatalf("%s: new request: %v", endpoint, err)
	}
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(os.Getenv("OPNSENSE_API_KEY")+":"+os.Getenv("OPNSENSE_API_SECRET"))))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", endpoint, err)
	}
	defer resp.Body.Close()

	var body map[string]map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Skipf("%s: unexpected response: %v", endpoint, err)
	}
	return body
}

func OptionPreCheck(t *testing.T, endpoint, monad, field string, values ...string) {
	t.Helper()
	AccPreCheck(t)

	body := getModel(t, endpoint)
	var options map[string]json.RawMessage
	if err := json.Unmarshal(body[monad][field], &options); err != nil {
		t.Skipf("%s: %s.%s has no options", endpoint, monad, field)
	}
	for _, v := range values {
		if _, ok := options[v]; !ok {
			t.Skipf("%s: option %q not available for %s.%s", endpoint, v, monad, field)
		}
	}
}

// FieldPreCheck skips the test unless the OPNsense model has (present true) or lacks (present false) monad.field, to test attributes that
// only exist from some OPNsense version on.
func FieldPreCheck(t *testing.T, endpoint, monad, field string, present bool) {
	t.Helper()
	AccPreCheck(t)

	if _, ok := getModel(t, endpoint)[monad][field]; ok != present {
		t.Skipf("%s: %s.%s present is %v, this test needs %v", endpoint, monad, field, ok, present)
	}
}

func Client() *api.Client {
	return api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
	})
}

func UUIDRegexp() *regexp.Regexp {
	return regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
}
