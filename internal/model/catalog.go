package model

import (
	"strings"
	"unicode"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The catalog turns an image reference into the two things a container diagram needs: what the
// thing is, and what it runs. Both are lookups, not inferences — MDL-05 and MDL-07 are CAT
// capabilities, and an image not in the table gets the honest default rather than a guess.
//
// Matching is on the exact image name, never a substring. supabase/postgres-meta is an
// application that manages a database, and darthsim/imgproxy is an image transformer rather
// than a proxy; both would be misfiled by any rule loose enough to also catch them.

type entry struct {
	kind core.Kind
	tech string // display name; the version is appended from the tag when there is one
}

var catalog = map[string]entry{
	// Relational
	"postgres":   {core.Datastore, "PostgreSQL"},
	"postgresql": {core.Datastore, "PostgreSQL"},
	"mysql":      {core.Datastore, "MySQL"},
	"mariadb":    {core.Datastore, "MariaDB"},
	"cockroach":  {core.Datastore, "CockroachDB"},
	// Microsoft's: the image's last segment alone is too generic for mssql/server, so it is keyed
	// with its namespace.
	"mssql/server":   {core.Datastore, "SQL Server"},
	"azure-sql-edge": {core.Datastore, "Azure SQL Edge"},

	// Key-value and document
	"redis":     {core.Datastore, "Redis"},
	"valkey":    {core.Datastore, "Valkey"},
	"memcached": {core.Datastore, "Memcached"},
	"mongo":     {core.Datastore, "MongoDB"},
	"etcd":      {core.Datastore, "etcd"},

	// Search and analytics
	"elasticsearch": {core.Datastore, "Elasticsearch"},
	"opensearch":    {core.Datastore, "OpenSearch"},
	"meilisearch":   {core.Datastore, "Meilisearch"},
	"typesense":     {core.Datastore, "Typesense"},
	"clickhouse":    {core.Datastore, "ClickHouse"},

	// Object storage
	"minio":     {core.Datastore, "MinIO"},
	"seaweedfs": {core.Datastore, "SeaweedFS"},

	// Messaging
	"rabbitmq": {core.Queue, "RabbitMQ"},
	"kafka":    {core.Queue, "Kafka"},
	"nats":     {core.Queue, "NATS"},

	// Edge — infrastructure, which the derivation rule keeps out of the container view
	"nginx":     {core.Proxy, "nginx"},
	"traefik":   {core.Proxy, "Traefik"},
	"haproxy":   {core.Proxy, "HAProxy"},
	"caddy":     {core.Proxy, "Caddy"},
	"envoy":     {core.Proxy, "Envoy"},
	"kong":      {core.Proxy, "Kong"},
	"tinyproxy": {core.Proxy, "tinyproxy"},
	"squid":     {core.Proxy, "Squid"},

	// Email caught in development: an SMTP server that delivers nothing, and shows what was sent
	"mailpit": {core.Application, "Mailpit"},
	"mailhog": {core.Application, "MailHog"},
}

// programs is what a built image runs, by the executable its Dockerfile's command starts (F-59):
// the same answers as the catalog, keyed by the program's name where it differs from the image's.
var programs = map[string]entry{
	"nginx": catalog["nginx"], "haproxy": catalog["haproxy"], "caddy": catalog["caddy"],
	"traefik": catalog["traefik"], "envoy": catalog["envoy"], "tinyproxy": catalog["tinyproxy"],
	"squid": catalog["squid"], "redis-server": catalog["redis"], "postgres": catalog["postgres"],
	"mysqld": catalog["mysql"], "mongod": catalog["mongo"], "minio": catalog["minio"],
	"weed": catalog["seaweedfs"], "mailpit": catalog["mailpit"], "MailHog": catalog["mailhog"],
}

// classifyProgram is classify for a service built rather than pulled: what the program its
// Dockerfile starts is, cited at the line that starts it, the lookup named. An unknown program is an
// application with no technology, as an unknown image is.
func classifyProgram(p core.Program) (core.Kind, string, core.Provenance) {
	e, ok := programs[p.Name]
	if !ok {
		return core.Application, "", core.Provenance{}
	}
	return e.kind, e.tech, core.Provenance{Origin: core.Catalog, File: p.Prov.File, Line: p.Prov.Line, Note: "program " + p.Name}
}

// classify returns what an image is, what it runs, and the evidence for the second answer.
//
// An unknown image is an application with no technology. That is the honest default: almost
// every custom-built service is an application, and leaving the technology empty says "not
// known from configuration" rather than inventing a stack. MDL-08 hands exactly this case to
// the semantic layer later.
func classify(image string) (kind core.Kind, tech string, prov core.Provenance) {
	name, tag := splitImage(image)

	e, ok := catalog[name]
	if ns := namespaced(image); !ok && ns != "" {
		e, ok = catalog[ns]
		name = ns
	}
	if !ok {
		return core.Application, "", core.Provenance{}
	}

	// The technology is not something the repository stated — a lookup table supplied it.
	// Recording that is PRV-02, and it is what makes AC-1 measurable: the criterion admits
	// catalog provenance, but only if the catalog actually leaves a trace.
	prov = core.Provenance{Origin: core.Catalog, Note: name}

	if v := version(tag); v != "" {
		return e.kind, e.tech + " " + v, prov
	}
	return e.kind, e.tech, prov
}

// namespaced is an image's last two path segments, without tag or digest: mcr.microsoft.com/mssql/server:2022
// is mssql/server.
func namespaced(image string) string {
	image, _, _ = strings.Cut(image, "@")
	parts := strings.Split(image, "/")
	if len(parts) < 2 {
		return ""
	}
	last, _, _ := strings.Cut(parts[len(parts)-1], ":")
	return strings.ToLower(parts[len(parts)-2] + "/" + last)
}

// splitImage reduces a reference to the image name and its tag. Registry, namespace and digest
// are all discarded: ghcr.io/immich-app/postgres:14-vectorchord0.4.3@sha256:bcf... is postgres,
// tagged 14-vectorchord0.4.3.
func splitImage(image string) (name, tag string) {
	if image == "" {
		return "", ""
	}

	// The digest comes last and never contains a slash.
	if i := strings.Index(image, "@"); i >= 0 {
		image = image[:i]
	}

	ref := image
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		ref = ref[i+1:]
	}

	if i := strings.Index(ref, ":"); i >= 0 {
		return strings.ToLower(ref[:i]), ref[i+1:]
	}
	return strings.ToLower(ref), ""
}

// version pulls the version out of a tag: the leading run of digits and dots, and nothing else.
// "14-alpine" is 14, "1.27" is 1.27, "16-vectorchord0.4.3" is 16.
//
// The whole prefix is kept rather than the major alone — "nginx 1" is wrong where "nginx 1.27"
// is right, and a long version like 17.6.1.136 is what the file actually says. A tag such as
// "release" or "latest" has no version and yields nothing: better a bare "PostgreSQL" than
// "PostgreSQL latest".
func version(tag string) string {
	// A leading v before a digit is how many projects spell a version: Mailpit's v1.29.0 is 1.29.0.
	if len(tag) > 1 && (tag[0] == 'v' || tag[0] == 'V') && unicode.IsDigit(rune(tag[1])) {
		tag = tag[1:]
	}
	end := 0
	for end < len(tag) && (unicode.IsDigit(rune(tag[end])) || tag[end] == '.') {
		end++
	}
	return strings.TrimRight(tag[:end], ".")
}
