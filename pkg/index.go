package pkg

import (
	"github.com/ghodss/yaml"
	"github.com/labstack/echo/v4"
	"helm.sh/helm/v3/pkg/repo"
	"k8s.io/klog"
)

// Handler
func IndexHandler(c echo.Context) error {
	c.Response().Header().Set("Content-Type", "application/x-yaml")
	data, err := genIndex()
	if err != nil {
		return err
	}
	_, err = c.Response().Write(data)
	return err
}

func genIndex() ([]byte, error) {
	index := repo.NewIndexFile()

	objects, err := GlobalBackend.ListObjects()
	if err != nil {
		return nil, err
	}
	index.Merge(createIndex(objects))

	return yaml.Marshal(index)
}

// createIndex create a repo index from list of objects
// 1. merge same name chart
// 2. create index
func createIndex(objects []HelmOCIConfig) *repo.IndexFile {
	index := repo.NewIndexFile()
	for _, object := range objects {
		// Charts with empty name/version (e.g. CI-pushed artifacts whose
		// Chart.yaml lacks both fields) must never reach the index: helm's
		// unmarshal leaves the embedded *chart.Metadata nil for entries with
		// no metadata fields, and captain panics in IndexFile.SortEntries
		// (ChartVersions.Less nil deref) — one such artifact crash-loops the
		// whole captain process (2026-08-19 UAT incident, project aiops).
		if object.Name == "" || object.Version == "" {
			klog.Warningf("skip chart with empty name/version, digest=%s (not served in index)", object.Digest)
			continue
		}
		versions, ok := index.Entries[object.Name]
		if ok {
			versions = append(versions, object.ToChartVersion())
			index.Entries[object.Name] = versions
		} else {
			index.Entries[object.Name] = repo.ChartVersions{object.ToChartVersion()}
		}
	}
	return index
}
