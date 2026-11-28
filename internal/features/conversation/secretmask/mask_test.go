package secretmask

import (
	"strings"
	"testing"
)

// TestSecretMaskScansProviderFormats pins the formats of
// credential-formats.ts:67-100 and the mask of credential-masks.ts:30-37: a
// prefixed key keeps its first eight characters and every other character
// becomes an asterisk.
func TestSecretMaskScansProviderFormats(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		raw   string
		keeps string
	}{
		{"sk", "token sk-abcdefghijklmnopqrstuvwxyz1 end", "sk-abcdefghijklmnopqrstuvwxyz1", "sk-abcde"},
		{"github", "ghp_" + strings.Repeat("a", 36), "ghp_" + strings.Repeat("a", 36), "ghp_aaaa"},
		{"aws", "AKIA" + strings.Repeat("B", 16), "AKIA" + strings.Repeat("B", 16), "AKIA" + strings.Repeat("B", 4)},
		{"slack", "xoxb-" + strings.Repeat("1", 12), "xoxb-" + strings.Repeat("1", 12), "xoxb-111"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			masked := Mask(tc.text)
			if strings.Contains(masked, tc.raw) {
				t.Fatalf("raw credential survived masking: %q", masked)
			}
			if !strings.Contains(masked, tc.keeps) {
				t.Fatalf("mask dropped the readable prefix %q: %q", tc.keeps, masked)
			}
			if !strings.Contains(masked, "*") {
				t.Fatalf("mask has no asterisks: %q", masked)
			}
		})
	}
	// Short look-alikes stay readable, and a hyphenated identifier is no key.
	for _, text := range []string{"sk-short", "plain text", "my-skill-name"} {
		if got := Mask(text); got != text {
			t.Fatalf("Mask(%q) = %q, want it unchanged", text, got)
		}
	}
	block := "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBg\n-----END PRIVATE KEY-----"
	blockMasked := Mask(block)
	if !strings.Contains(blockMasked, "-----BEGIN PRIVATE KEY-----") || !strings.Contains(blockMasked, "-----END PRIVATE KEY-----") {
		t.Fatalf("key block lost its BEGIN/END lines: %q", blockMasked)
	}
	if strings.Contains(blockMasked, "MIIEvQIBADANBg") {
		t.Fatalf("key block body survived: %q", blockMasked)
	}
}

// TestSecretMaskAddressAndJWTDisplay checks what a reader sees in sent text.
func TestSecretMaskAddressAndJWTDisplay(t *testing.T) {
	jwt := "eyJabcdefgh.eyJijklmnop.qrstuvwx"
	cases := []struct {
		name string
		text string
		want string
	}{
		{"URL password only", "connect https://alice:secret@example.test/path?q=ok#here", "connect https://alice:******@example.test/path?q=ok#here"},
		{"custom scheme and password colon", "git+ssh://alice:pa:ss@host:22/repo", "git+ssh://alice:*****@host:22/repo"},
		{"empty username", "https://:secret@host", "https://:******@host"},
		{"scheme maximum", "abcdefghijklmnop://a:secret@host", "abcdefghijklmnop://a:******@host"},
		{"username maximum", "https://" + strings.Repeat("a", 256) + ":secret@host", "https://" + strings.Repeat("a", 256) + ":******@host"},
		{"unicode username maximum", "https://" + strings.Repeat("🔑", 128) + ":secret@host", "https://" + strings.Repeat("🔑", 128) + ":******@host"},
		{"JWT header maximum", "eyJ" + strings.Repeat("a", 2048) + ".eyJijklmnop.qrstuvwx", "eyJaaaaa" + strings.Repeat("*", 2064)},
		{"unicode password", "https://用户:密🔑码@host", "https://用户:***@host"},
		{"provider password fully hidden", "https://alice:sk-abcdefghijklmnopqrstuvwxyz1@host", "https://alice:******************************@host"},
		{"JWT password fully hidden", "https://alice:" + jwt + "@host", "https://alice:********************************@host"},
		{"multiple addresses", "https://a:one@host https://b:two@host", "https://a:***@host https://b:***@host"},
		{"JWT three segments", "Bearer " + jwt + ". next", "Bearer eyJabcde************************. next"},
		{"JWT underscore and dash", "eyJabcd_efgh.eyJijkl-mnop.qrst_uvwx", "eyJabcd_***************************"},
		{"URL then JWT", "https://a:secret@host " + jwt, "https://a:******@host eyJabcde************************"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Mask(tc.text); got != tc.want {
				t.Fatalf("visible text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSecretMaskLeavesAddressAndJWTLookalikesReadable(t *testing.T) {
	for _, text := range []string{
		"https://alice@host", "https://alice:@host", "x://alice:secret@host",
		"HTTPS://alice:secret@host", "_https://alice:secret@host", "abcdefghijklmnopq://a:secret@host",
		"https://alice:sec/ret@host", "https://alice:sec?ret@host", "https://alice:sec#ret@host",
		"https://alice:sec ret@host", "https://alice:sec\u00a0ret@host",
		"https://" + strings.Repeat("a", 257) + ":secret@host",
		"https://" + strings.Repeat("🔑", 129) + ":secret@host",
		"eyJabcdefg.eyJijklmnop.qrstuvwx", "eyJabcdefgh.eyJijklmno.qrstuvwx",
		"eyJabcdefgh.eyJijklmnop.qrstuvw", "eyJabcdefgh.abcdefghijk.qrstuvwx",
		"eyJ" + strings.Repeat("a", 2049) + ".eyJijklmnop.qrstuvwx",
		"wordeyJabcdefgh.eyJijklmnop.qrstuvwx",
	} {
		if got := Mask(text); got != text {
			t.Fatalf("lookalike changed: %q => %q", text, got)
		}
	}
}

// These boundaries follow credential-scanner.ts and credential-masks.ts, including
// the cases where a credential ends before the surrounding text does.
func TestSecretMaskOfficialFormatBoundaries(t *testing.T) {
	begin := "-----BEGIN PRIVATE KEY-----"
	end := "-----END PRIVATE KEY-----"
	cases := []struct {
		name string
		text string
		want string
	}{
		{"Google trailing key characters", "AIza" + strings.Repeat("a", 36), "AIzaaaaa" + strings.Repeat("*", 31) + "a"},
		{"bounded lowercase suffix", "AKIA" + strings.Repeat("B", 16) + "a", "AKIA" + strings.Repeat("B", 16) + "a"},
		{"bounded underscore suffix", "LTAI" + strings.Repeat("a", 12) + "_", "LTAI" + strings.Repeat("a", 12) + "_"},
		{"bounded dash delimiter", "AKIA" + strings.Repeat("B", 16) + "-", "AKIABBBB" + strings.Repeat("*", 12) + "-"},
		{"certificate stays readable", "-----BEGIN CERTIFICATE-----\nbody\n-----END CERTIFICATE-----", "-----BEGIN CERTIFICATE-----\nbody\n-----END CERTIFICATE-----"},
		{"invalid private key label", "-----BEGIN private KEY-----\nbody", "-----BEGIN private KEY-----\nbody"},
		{"private key label maximum", "-----BEGIN " + strings.Repeat("A", 40) + "PRIVATE KEY-----\nbody", "-----BEGIN " + strings.Repeat("A", 40) + "PRIVATE KEY-----\n****"},
		{"private key label too long", "-----BEGIN " + strings.Repeat("A", 41) + "PRIVATE KEY-----\nbody", "-----BEGIN " + strings.Repeat("A", 41) + "PRIVATE KEY-----\nbody"},
		{"END trailing prose", begin + "\nbody\n" + end + " readable", begin + "\n****\n" + end + " readable"},
		{"inline END is hidden", begin + "\nbody" + end + " readable", begin + "\n" + strings.Repeat("*", 29) + " readable"},
		{"invalid END before valid END", begin + "\nbody\n-----END CERTIFICATE-----\nsecret\n" + end, begin + "\n****\n" + strings.Repeat("*", 25) + "\n******\n" + end},
		{"key after END on same line", begin + "\nbody\n" + end + " sk-abcdefghijklmnopqrstuvwxyz1", begin + "\n****\n" + end + " sk-abcde**********************"},
		{"one line Unicode key body", begin + "🔑" + end + " readable", strings.Repeat("*", 53) + " readable"},
		{"CRLF key block", begin + "\r\n密🔑码\r\n" + end, begin + "\r\n***\r\n" + end},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Mask(tc.text); got != tc.want {
				t.Fatalf("visible text = %q, want %q", got, tc.want)
			}
		})
	}
}
