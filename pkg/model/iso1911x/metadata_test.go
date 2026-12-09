package iso1911x

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pdok/pdok-metadata-tool/v2/pkg/model/inspire"
)

const serviceMetadataStandard = "ISO19119"
const datasetMetadataStandard = "ISO19115"

func TestMDMetadata_GetKeywords(t *testing.T) {
	tests := []struct {
		name         string
		standard     string
		filename     string
		wantKeywords []string
	}{
		{
			name:     "Service INSPIRE and HVD",
			standard: serviceMetadataStandard,
			filename: "39d03482-fef0-4706-8f66-16ffb2617155.xml",
			wantKeywords: []string{
				"Kwetsbaar gebied",
				"Richtlijn 91/271/EEG",
				"31991L0271",
				"Agglomeraties",
			},
		},
		{
			name:     "Dataset INSPIRE and HVD",
			standard: datasetMetadataStandard,
			filename: "5951efa2-1ff3-4763-a966-a2f5497679ee.xml",
			wantKeywords: []string{
				"vervoersnetwerken",
				"waterwegen",
				"transport networks",
				"water",
				"transport",
				"haven",
				"veerverbinding",
				"Nationaal",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join("..", "..", "..", "examples", tt.standard, tt.filename)
			md := loadMDMetadataFromXML(t, filename)

			if gotKeywords := md.GetKeywords(); !reflect.DeepEqual(gotKeywords, tt.wantKeywords) {
				t.Errorf("GetKeywords() = %v, want %v", gotKeywords, tt.wantKeywords)
			}
		})
	}
}

func loadMDMetadataFromXML(t *testing.T, path string) MDMetadata {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}

	var md MDMetadata
	//nolint:musttag
	if err := xml.Unmarshal(data, &md); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}

	return md
}

func TestMDMetadata_GetLicenseURL(t *testing.T) {
	tests := []struct {
		name           string
		standard       string
		filename       string
		wantLicenseURL string
	}{
		{
			name:           "Service Creative Commons license",
			standard:       serviceMetadataStandard,
			filename:       "39d03482-fef0-4706-8f66-16ffb2617155.xml",
			wantLicenseURL: "https://creativecommons.org/publicdomain/zero/1.0/deed.nl",
		},
		{
			name:           "Dataset Creative Commons license",
			standard:       datasetMetadataStandard,
			filename:       "5951efa2-1ff3-4763-a966-a2f5497679ee.xml",
			wantLicenseURL: "http://creativecommons.org/publicdomain/mark/1.0/deed.nl",
		},
		{
			name:           "Service Geo Gedeeld license",
			standard:       serviceMetadataStandard,
			filename:       "392e6a4e-5274-11ea-954f-080027325297.xml",
			wantLicenseURL: "https://www.routedatabank.nl/uitleveringsbeleid/",
		},
		{
			name:           "Dataset Geo Gedeeld license",
			standard:       datasetMetadataStandard,
			filename:       "25d77eb3-c4f6-4e6a-b974-8a93a1ace20a.xml",
			wantLicenseURL: "https://www.routedatabank.nl/uitleveringsbeleid/",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join("..", "..", "..", "examples", tt.standard, tt.filename)
			md := loadMDMetadataFromXML(t, filename)

			if gotLicenseURL := md.GetLicense().Url; !reflect.DeepEqual(
				gotLicenseURL,
				tt.wantLicenseURL,
			) {
				t.Errorf("GetLicenseURL() = %v, want %v", gotLicenseURL, tt.wantLicenseURL)
			}
		})
	}
}

func TestMDMetadata_GetInspireVariantForDataset(t *testing.T) {
	tests := []struct {
		name string
		xml  string
		want inspire.InspireVariant
	}{
		{
			name: "empty report before conformant 1089/2010 and data specification returns harmonised",
			xml: `<MD_Metadata>
				<dataQualityInfo><DQ_DataQuality>
					<report><DQ_DomainConsistency><result/></DQ_DomainConsistency></report>
					<report><DQ_DomainConsistency><result><DQ_ConformanceResult>
						<specification><CI_Citation><title>
							<Anchor href="http://data.europa.eu/eli/reg/2010/1089">VERORDENING (EU) Nr. 1089/2010 VAN DE COMMISSIE</Anchor>
						</title></CI_Citation></specification>
						<pass><Boolean>true</Boolean></pass>
					</DQ_ConformanceResult></result></DQ_DomainConsistency></report>
					<report><DQ_DomainConsistency><result><DQ_ConformanceResult>
						<specification><CI_Citation><title>
							<CharacterString>Data Specification on Administrative Units – Technical Guidelines</CharacterString>
						</title></CI_Citation></specification>
						<pass><Boolean>true</Boolean></pass>
					</DQ_ConformanceResult></result></DQ_DomainConsistency></report>
				</DQ_DataQuality></dataQualityInfo>
			</MD_Metadata>`,
			want: inspire.Harmonised,
		},
		{
			name: "conformant 1089/2010 with non-conformant data specification returns as-is",
			xml: `<MD_Metadata>
				<dataQualityInfo><DQ_DataQuality>
					<report><DQ_DomainConsistency><result><DQ_ConformanceResult>
						<specification><CI_Citation><title>
							<CharacterString>VERORDENING (EU) Nr. 1089/2010 VAN DE COMMISSIE</CharacterString>
						</title></CI_Citation></specification>
						<pass><Boolean>true</Boolean></pass>
					</DQ_ConformanceResult></result></DQ_DomainConsistency></report>
					<report><DQ_DomainConsistency><result><DQ_ConformanceResult>
						<specification><CI_Citation><title>
							<CharacterString>INSPIRE Data Specification on Protected sites and Technical Guidelines</CharacterString>
						</title></CI_Citation></specification>
						<pass><Boolean>false</Boolean></pass>
					</DQ_ConformanceResult></result></DQ_DomainConsistency></report>
				</DQ_DataQuality></dataQualityInfo>
			</MD_Metadata>`,
			want: inspire.AsIs,
		},
		{
			name: "non-conformant 1089/2010 returns as-is",
			xml: `<MD_Metadata>
				<dataQualityInfo><DQ_DataQuality>
					<report><DQ_DomainConsistency><result><DQ_ConformanceResult>
						<specification><CI_Citation><title>
							<CharacterString>VERORDENING (EU) Nr. 1089/2010 VAN DE COMMISSIE</CharacterString>
						</title></CI_Citation></specification>
						<pass><Boolean>false</Boolean></pass>
					</DQ_ConformanceResult></result></DQ_DomainConsistency></report>
				</DQ_DataQuality></dataQualityInfo>
			</MD_Metadata>`,
			want: inspire.AsIs,
		},
		{
			name: "no 1089/2010 report returns empty",
			xml: `<MD_Metadata>
				<dataQualityInfo><DQ_DataQuality>
					<report><DQ_DomainConsistency><result/></DQ_DomainConsistency></report>
				</DQ_DataQuality></dataQualityInfo>
			</MD_Metadata>`,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var md MDMetadata
			//nolint:musttag
			if err := xml.Unmarshal([]byte(tt.xml), &md); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}

			if got := md.GetInspireVariantForDataset(); got != tt.want {
				t.Errorf("GetInspireVariantForDataset() = %q, want %q", got, tt.want)
			}
		})
	}
}
