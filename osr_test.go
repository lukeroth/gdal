package gdal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetFromUserInputEx_AcceptsDefinition(t *testing.T) {
	// given
	sr := CreateSpatialReference("")
	defer sr.Destroy()

	// when
	err := sr.SetFromUserInputEx("EPSG:4326", SetFromUserInputNoFileAccess, SetFromUserInputNoNetworkAccess)

	// then
	if err != nil {
		t.Fatalf("SetFromUserInputEx() = %v, want no error", err)
	}
	if sr.IsNull() || !sr.IsGeographic() {
		t.Errorf("spatial reference is not the geographic one of EPSG:4326")
	}
}

func TestSetFromUserInputEx_DoesNotReadFileWhenFileAccessIsOff(t *testing.T) {
	// given
	source := CreateSpatialReference("")
	defer source.Destroy()
	if err := source.FromEPSG(4326); err != nil {
		t.Fatalf("cannot create EPSG:4326: %v", err)
	}
	wkt, err := source.ToWKT()
	if err != nil {
		t.Fatalf("cannot build WKT: %v", err)
	}
	path := filepath.Join(t.TempDir(), "crs.wkt")
	if err := os.WriteFile(path, []byte(wkt), 0o600); err != nil {
		t.Fatalf("cannot write WKT file: %v", err)
	}
	sr := CreateSpatialReference("")
	defer sr.Destroy()

	// when
	err = sr.SetFromUserInputEx(path, SetFromUserInputNoFileAccess, SetFromUserInputNoNetworkAccess)

	// then
	if err == nil {
		t.Errorf("SetFromUserInputEx(%q) = nil, want an error because file access is off", path)
	}
}

func TestSetFromUserInputEx_ReadsFileWithoutOptions(t *testing.T) {
	// given
	source := CreateSpatialReference("")
	defer source.Destroy()
	if err := source.FromEPSG(4326); err != nil {
		t.Fatalf("cannot create EPSG:4326: %v", err)
	}
	wkt, err := source.ToWKT()
	if err != nil {
		t.Fatalf("cannot build WKT: %v", err)
	}
	path := filepath.Join(t.TempDir(), "crs.wkt")
	if err := os.WriteFile(path, []byte(wkt), 0o600); err != nil {
		t.Fatalf("cannot write WKT file: %v", err)
	}
	sr := CreateSpatialReference("")
	defer sr.Destroy()

	// when
	err = sr.SetFromUserInputEx(path)

	// then
	if err != nil {
		t.Errorf("SetFromUserInputEx(%q) = %v, want no error", path, err)
	}
}
