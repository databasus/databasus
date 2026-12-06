# user-sessions Specification

## Purpose
Keeps each signed-in browser's session on the server, so a session can be listed, lasts until the user signs out, and ends at once when the user signs out or when an account change requires a new sign-in.

## Requirements

### Requirement: A completed sign-in sets the session cookie

Every way of completing a sign-in SHALL create a new session and answer with a `Set-Cookie` header for the cookie `databasus_session` with `HttpOnly`, `SameSite=Strict`, `Path=/api` and a `Max-Age` of 400 days, the longest lifetime browsers keep a cookie. The response body SHALL identify the user only by ID and SHALL carry neither the token nor the email address. A step that does not complete the sign-in, such as a password step that waits for a second factor, SHALL set no cookie.

#### Scenario: Password sign-in without a second factor

- **WHEN** a user signs in with a correct password on an instance that requires no second factor
- **THEN** the response sets `databasus_session` with `HttpOnly`, `SameSite=Strict`, `Path=/api` and `Max-Age=34560000`
- **AND** the response body holds the user's ID and neither a token nor an email address

#### Scenario: Every completing step sets the cookie

- **WHEN** a sign-in completes through an emailed code, an authenticator app code, a recovery code, a required app setup, GitHub, Google, the first registration, an open registration or a sign-up by invitation
- **THEN** that response sets the session cookie and its body holds neither a token nor an email address
- **AND** the answer to a required app setup still carries the new recovery codes

#### Scenario: A step that waits for a second factor

- **WHEN** a correct password is answered with a pending sign-in that waits for an emailed code or an app code
- **THEN** the response sets no session cookie

### Requirement: The cookie is marked Secure when the browser uses HTTPS

The session cookie SHALL carry `Secure` when the request reached the server over TLS, when it carries `X-Forwarded-Proto: https`, or when its `Origin` starts with `https://`. Otherwise the cookie SHALL NOT carry `Secure`, so a browser that opens the instance over plain HTTP on a local address keeps it.

#### Scenario: HTTPS behind a proxy that reports the scheme

- **WHEN** a sign-in arrives over plain HTTP with `X-Forwarded-Proto: https`
- **THEN** the session cookie carries `Secure`

#### Scenario: HTTPS behind a proxy that does not report the scheme

- **WHEN** a sign-in arrives over plain HTTP without `X-Forwarded-Proto` and with `Origin: https://backups.example.com`
- **THEN** the session cookie carries `Secure`

#### Scenario: Plain HTTP on a local network

- **WHEN** a sign-in arrives over plain HTTP with `Origin: http://192.168.1.20:4005` and no forwarded scheme
- **THEN** the session cookie does not carry `Secure`

### Requirement: The server keeps no usable copy of a session token

A session token SHALL be 32 random bytes encoded as unpadded base64url and SHALL carry no data. The server SHALL store only the token's SHA-256 digest, the user, the kind of device, the creation time and the last use. It SHALL NOT store the token itself, the User-Agent or the client's IP address.

#### Scenario: A session is stored

- **WHEN** a user signs in
- **THEN** the stored session holds the digest of the cookie's token and not the token
- **AND** it holds neither the request's User-Agent nor its IP address

#### Scenario: Tokens are unrelated to the account

- **WHEN** the same user signs in twice
- **THEN** the two tokens differ and neither reveals the user's ID, role or the time of sign-in

### Requirement: A session has no time limit

A session SHALL authorize requests until a sign-out, a sign-out on all devices, an account change that ends every session of its user, or a recovery from a Databasus backup ends it. No amount of time since the sign-in or since the last use SHALL end it. Each authorized request SHALL count as a use, recorded at most once every 5 minutes per session. A request with an ended session SHALL get `401` with `code` `unauthenticated`.

#### Scenario: A session nobody used for a year

- **WHEN** a session's last recorded use is a year ago and the browser sends its cookie
- **THEN** the request is authorized

#### Scenario: Regular use past 90 days

- **WHEN** a session is used once a month for five months after its sign-in
- **THEN** each request with its cookie is authorized

#### Scenario: Frequent requests do not rewrite the last use

- **WHEN** a session sends several requests within 5 minutes of its recorded last use
- **THEN** its recorded last use stays unchanged until a request arrives 5 minutes or more after it

### Requirement: A recorded use renews the session cookie

A request that records a use SHALL answer with a `Set-Cookie` header that sets `databasus_session` again with the same token and the attributes of a sign-in, so the browser keeps the cookie while it uses the session. A request that records no use SHALL set no cookie. An operation that sets or deletes the cookie itself SHALL answer with its own `Set-Cookie` header instead.

#### Scenario: A use renews the cookie

- **WHEN** a request arrives 5 minutes or more after the session's recorded last use
- **THEN** the response sets `databasus_session` with the same token and `Max-Age=34560000`

#### Scenario: A sign-out that records a use

- **WHEN** a sign-out arrives 5 minutes or more after the session's recorded last use
- **THEN** the response deletes `databasus_session`

#### Scenario: A request soon after the last use

- **WHEN** a request arrives less than 5 minutes after the session's recorded last use
- **THEN** the response sets no cookie

### Requirement: Signing out ends the current session

Signing out SHALL end the session that sends the request and answer with a `Set-Cookie` header that deletes `databasus_session`. The user's other sessions SHALL keep working.

#### Scenario: A user signs out in one browser

- **WHEN** a user signed in in two browsers signs out in the first
- **THEN** the response deletes the session cookie and the first browser's old cookie gets `401`
- **AND** the second browser's session keeps working

### Requirement: A user can sign out on all devices

A signed-in user SHALL be able to end every session of their account with one request, the session that sends it included. The response SHALL delete `databasus_session`. Sessions of other users SHALL keep working.

#### Scenario: Signing out everywhere

- **WHEN** a user signed in in three browsers signs out on all devices from one of them
- **THEN** each of the three cookies gets `401` with `code` `unauthenticated`
- **AND** the response deletes the session cookie in the browser that sent it

#### Scenario: Another user is not affected

- **WHEN** a user signs out on all devices while another user is signed in
- **THEN** the other user's session keeps working

### Requirement: Account changes that need a new sign-in end every session

Each of these SHALL end every session of the affected user in the same transaction as the change: a password change in the profile, a password reset with an emailed code, a password change from the host console, a deactivation, and a reset of the user's authenticator app by an administrator or from the host. A change that is refused or rolled back SHALL end no session. A later reactivation SHALL NOT bring an ended session back.

#### Scenario: The user changes their own password

- **WHEN** a user signed in in two browsers changes the password in one of them
- **THEN** both sessions get `401` and the response to the change deletes the session cookie

#### Scenario: A password reset with an emailed code

- **WHEN** a user completes a password reset with the emailed code
- **THEN** every session of that user gets `401`

#### Scenario: A password change from the host console

- **WHEN** an operator changes a user's password from the host console
- **THEN** every session of that user gets `401`

#### Scenario: Deactivation and reactivation

- **WHEN** an administrator deactivates a user and later reactivates them
- **THEN** every session the user had before the deactivation still gets `401`, and the user signs in again

#### Scenario: A sign-in that races a password change

- **WHEN** a sign-in has checked the old password and a password change commits before its session is stored
- **THEN** the sign-in is refused with `password_incorrect` and no session is created

#### Scenario: An authenticator app reset

- **WHEN** an administrator or an operator on the host resets a user's authenticator app
- **THEN** every session of that user gets `401`

#### Scenario: A refused change

- **WHEN** a password change is refused or its transaction rolls back
- **THEN** every session of the user keeps working

### Requirement: A user lists only their own active sessions

A signed-in user SHALL be able to list their own active sessions. Each item SHALL carry the session's ID, its kind of device, its creation time, its last recorded use and whether it is the session that sends the request. The list SHALL hold no session of another user and no ended session. It SHALL be ordered by last use, newest first, and paged with a cursor.

#### Scenario: Two users with several sessions

- **WHEN** a user with two sessions lists sessions while another user also has sessions
- **THEN** the list holds exactly the user's two sessions, with the requesting one marked as current

#### Scenario: An ended session is not listed

- **WHEN** the user signed out in one of their sessions
- **THEN** the list does not hold it

#### Scenario: Order and paging

- **WHEN** a user with three sessions whose last recorded uses differ lists sessions with a limit of 2
- **THEN** the first page holds the two most recently used sessions, newest first, with a cursor
- **AND** the page after that cursor holds the third session and no further cursor

### Requirement: The kind of device is fixed at sign-in from the browser's description

At sign-in the server SHALL classify the request's User-Agent as one of `IPHONE`, `IPAD`, `ANDROID`, `WINDOWS`, `MACOS`, `LINUX` and `OTHER`, and SHALL keep only that value. A missing or unrecognized User-Agent SHALL give `OTHER`. The value SHALL NOT change after the sign-in.

#### Scenario: Common browsers

- **WHEN** users sign in from Safari on an iPhone, Chrome on Android, Edge on Windows, Safari on macOS and Firefox on Linux
- **THEN** their sessions list `IPHONE`, `ANDROID`, `WINDOWS`, `MACOS` and `LINUX`

#### Scenario: An unknown client

- **WHEN** a sign-in request carries no User-Agent
- **THEN** its session lists `OTHER`

### Requirement: Sessions from before this release stop working

Upgrading to this release SHALL end every session issued by an earlier release. A token an earlier release issued SHALL get `401` with `code` `unauthenticated` whether it arrives in a cookie or in an `Authorization` header.

#### Scenario: A browser signed in before the upgrade

- **WHEN** a user who signed in before the upgrade opens the upgraded instance
- **THEN** the interface shows the sign-in screen, and signing in again works

#### Scenario: A token from the earlier release reaches the API

- **WHEN** a client sends a token the previous release issued, once as `Authorization: Bearer <token>` and once in the `databasus_session` cookie
- **THEN** both requests get `401` with `code` `unauthenticated`
