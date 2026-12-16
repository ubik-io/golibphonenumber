package golibphonenumber

import (
	"fmt"
	"regexp"
	"testing"
)

// Google's metadata is compiled in metagen.go. When it is old, every number of
// an area code opened since then is refused: Parse accepts it, but
// GetRegionCodeForNumber returns "" and IsValidNumber returns false. The
// services that route calls or validate a form then refuse a real number.
func TestRecentNANPAreaCodes(t *testing.T) {
	areaCodesByRegion := map[string][]string{
		"CA": {"257", "273", "633", "879", "942"},
		"US": {
			"227", "235", "274", "324", "327", "329", "353", "363", "369",
			"532", "645", "686", "728", "730", "738", "748", "821", "975",
		},
	}

	// These two are not geographical: 5XX and 6XX codes for personal numbers.
	personalAreaCodes := map[string]bool{"532": true, "633": true}

	for region, areaCodes := range areaCodesByRegion {
		for _, areaCode := range areaCodes {
			t.Run(region+" "+areaCode, func(t *testing.T) {
				num, err := Parse("+1"+areaCode+"2340123", "")
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				if got := GetRegionCodeForNumber(num); got != region {
					t.Errorf("GetRegionCodeForNumber = %q, want %q", got, region)
				}
				if !IsValidNumber(num) {
					t.Error("IsValidNumber = false, want true")
				}
				wantType := FIXED_LINE_OR_MOBILE
				if personalAreaCodes[areaCode] {
					wantType = PERSONAL_NUMBER
				}
				if got := GetNumberType(num); got != wantType {
					t.Errorf("GetNumberType = %v, want %v", got, wantType)
				}
				want := fmt.Sprintf("(%s) 234-0123", areaCode)
				if got := Format(num, NATIONAL); got != want {
					t.Errorf("Format NATIONAL = %q, want %q", got, want)
				}
			})
		}
	}
}

// A number dialled with its 1 from Canada is read with the region "CA". With
// the metadata of October 2023, "19172340123" became +119172340123: Canada's
// general pattern did not match 91X to 99X, so the 1 was kept as a digit.
func TestDialledWithOneFromCanada(t *testing.T) {
	for areaCode := 200; areaCode < 1000; areaCode++ {
		dialled := fmt.Sprintf("1%d2340123", areaCode)
		for _, region := range []string{"CA", "US"} {
			num, err := Parse(dialled, region)
			if err != nil {
				t.Errorf("Parse(%s, %s): %v", dialled, region, err)
				continue
			}
			if got := Format(num, E164); got != "+"+dialled {
				t.Errorf("Parse(%s, %s) = %s, want +%s", dialled, region, got, dialled)
			}
		}
	}
}

// countrycodetoregionmap.go is written by hand while metagen.go is generated.
// A region that is only in one of them is either never recognized or has no
// metadata, so an update of metagen.go must fail here until both agree.
func TestRegionMapMatchesMetadata(t *testing.T) {
	collection := metadataOrFatal(t)

	// Known difference, older than this test: Google gives the Vatican +39, as
	// Italy, and the map gives it +379. Its numbers are reported as "IT".
	// Moving it to +39 would make GetRegionCodeForNumber return "" instead of
	// "IT" for an invalid Italian number.
	known := map[string]bool{"39 VA": true, "379 VA": true}

	inMetadata := map[string]bool{}
	for _, meta := range collection.GetMetadata() {
		inMetadata[fmt.Sprintf("%d %s", meta.GetCountryCode(), meta.GetId())] = true
	}
	inMap := map[string]bool{}
	for countryCode, regions := range CountryCodeToRegion {
		for _, region := range regions {
			inMap[fmt.Sprintf("%d %s", countryCode, region)] = true
		}
	}

	for key := range inMetadata {
		if !inMap[key] && !known[key] {
			t.Errorf("%s is in metagen.go but not in CountryCodeToRegion", key)
		}
	}
	for key := range inMap {
		if !inMetadata[key] && !known[key] {
			t.Errorf("%s is in CountryCodeToRegion but not in metagen.go", key)
		}
	}
}

// The patterns are compiled with regexp.MustCompile the first time a number
// needs them, so one that Go does not support would panic in a running service.
func TestMetadataPatternsCompile(t *testing.T) {
	for _, meta := range metadataOrFatal(t).GetMetadata() {
		patterns := []string{
			meta.GetInternationalPrefix(),
			meta.GetNationalPrefixForParsing(),
			meta.GetLeadingDigits(),
		}
		for _, desc := range []*PhoneNumberDesc{
			meta.GetGeneralDesc(), meta.GetFixedLine(), meta.GetMobile(),
			meta.GetTollFree(), meta.GetPremiumRate(), meta.GetSharedCost(),
			meta.GetPersonalNumber(), meta.GetVoip(), meta.GetPager(),
			meta.GetUan(), meta.GetVoicemail(), meta.GetNoInternationalDialling(),
		} {
			patterns = append(patterns, desc.GetNationalNumberPattern())
		}
		for _, format := range append(meta.GetNumberFormat(), meta.GetIntlNumberFormat()...) {
			patterns = append(patterns, format.GetPattern())
			patterns = append(patterns, format.GetLeadingDigitsPattern()...)
		}
		for _, pattern := range patterns {
			if _, err := regexp.Compile("^(?:" + pattern + ")$"); err != nil {
				t.Errorf("%d %s: %v", meta.GetCountryCode(), meta.GetId(), err)
			}
		}
	}
}

func metadataOrFatal(t *testing.T) *PhoneMetadataCollection {
	t.Helper()
	collection, err := metadataCollection()
	if err != nil {
		t.Fatal(err)
	}
	if len(collection.GetMetadata()) == 0 {
		t.Fatal("no metadata")
	}
	return collection
}
