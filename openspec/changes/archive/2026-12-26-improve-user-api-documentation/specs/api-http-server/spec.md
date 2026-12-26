## ADDED Requirements

### Requirement: Anyone can read the installed user API contract

In production and development, `GET /api/docs/openapi.yaml` SHALL return `200` with media type `application/yaml` and the running build's complete user OpenAPI document without requiring a session or token. The document SHALL contain no instance data, credentials or verification-agent contract. The rule rejecting a session cookie and a Bearer credential together SHALL still apply.

#### Scenario: An agent discovers the API before signing in

- **WHEN** an agent requests `GET /api/docs/openapi.yaml` without credentials in either mode
- **THEN** the response is `200` with the user contract as YAML and the API base URL `/api/v1`
- **AND** the response sets no session cookie

#### Scenario: The caller sends conflicting credentials

- **WHEN** a request for the page, script or YAML carries both a session cookie and a Bearer credential
- **THEN** the server returns `400 invalid_request` without using either credential

### Requirement: Interactive user API reference

In both modes `GET /api/docs` SHALL serve a public HTML page that renders the installed user contract with locally bundled Scalar. It SHALL provide search, schemas, curl examples and interactive requests without loading external resources. Requests SHALL use the existing API access checks.

#### Scenario: Exploring the installed API

- **WHEN** a visitor opens `/api/docs` before signing in
- **THEN** the browser loads `/api/docs/scalar.js` and `/api/docs/openapi.yaml` from the same instance
- **AND** the visitor can inspect a curl example and send a request to `/api/v1/system/health`

## RENAMED Requirements

- FROM: `### Requirement: The application serves no API documentation interface`
- TO: `### Requirement: Legacy Swagger paths remain unavailable`

## MODIFIED Requirements

### Requirement: Legacy Swagger paths remain unavailable

The application SHALL NOT serve Swagger UI or its legacy generated description in production or development. Requests to their former paths SHALL return the same `404` `Problem` with `code` `not_found` as any unknown path under `/api/`.

#### Scenario: Documentation requested on an installed instance

- **WHEN** a client requests `GET /api/v1/docs/swagger/index.html` from the application with `ENV_MODE=production`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

#### Scenario: API description requested on an installed instance

- **WHEN** a client requests `GET /api/v1/docs/swagger/doc.json` from the application with `ENV_MODE=production`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

#### Scenario: Documentation requested during local development

- **WHEN** a developer opens `/api/v1/docs/swagger/index.html` on the application with `ENV_MODE=development`
- **THEN** the response status is `404`, the content type is `application/problem+json` and the body's `code` is `not_found`

### Requirement: A contract route without an operation answers 500

A route mounted among the API operations whose method and path neither contract describes SHALL answer `500` with code `internal` without running its handler. The log SHALL name the method and path. No API controller SHALL bypass the contract or access checks. Only `GET /api/docs`, `GET /api/docs/scalar.js` and `GET /api/docs/openapi.yaml` are published separately under `/api/`. Unknown API paths SHALL keep returning `404`.

#### Scenario: An operation is mounted but missing from the contract

- **WHEN** an API route is mounted for a method and path neither contract describes, and a client calls it
- **THEN** the response is 500 with code `internal`, the handler does not run, and the log names the method and path

#### Scenario: A caller guesses another document

- **WHEN** a caller requests `GET /api/docs/agent.yaml`
- **THEN** the server returns `404 not_found` without publishing another document
