package docs

import "testing"

func TestSwaggerDocsPackageLoads(t *testing.T) {
	if SwaggerInfo.Title == "" {
		t.Fatal("swagger title should be set")
	}
}
