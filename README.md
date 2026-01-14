# Mock SSO Flow

A program that demonstrates OAuth 2.0 authorization code flow.

## What it does

Simulates a complete SSO login:

1. Redirects to identity provider
2. User logs in and gets auth code
3. Exchanges auth code for tokens
4. Verifies the tokens

## Run it

```bash
go run sso_flow.go
```

## Test accounts

- `user@example.com` / `password123`
- `admin@example.com` / `admin456`

## How to use

1. Run the program
2. Enter username and password
3. Copy the auth code it gives you
4. Paste it when asked
5. See the tokens get verified

## Example

```
Step 2: IdP Login
Username: user@example.com
Password: password123

Login OK
Auth Code: XYZ123dXNlckBl

Step 3: Token Exchange
Enter auth code: XYZ123dXNlckBl

{ id_token: "eyJhbGc...", access_token: "xyz.access. dXNlc..." }

Step 4: Token Verification
✓ Tokens not empty
✓ Valid structure (3 parts)
✓ Contains expected claims

Token Verified
```

## What gets verified

- Token isn't empty
- Has 3 parts (header. payload.signature)
- Contains required claims: sub, exp, iat
