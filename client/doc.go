// Package client implements the HTTP transport layer for İzmir Open Data.
//
// It supports four upstream backends: the legacy Open API (Get), the newer Open
// Data API (GetOpenData), the CKAN catalog and datastore API
// (GetCKAN, GetCKANDump), and streaming CSV datasets (StreamCSV, GetCSV).
package client
