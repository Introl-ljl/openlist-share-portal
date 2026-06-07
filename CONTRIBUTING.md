# Contributing

Thanks for helping improve OpenList External Web.

## Development

Use Go 1.24+ and Node.js 20+.

```bash
cd web
npm install
npm run test
npm run build

cd ..
go test ./...
```

## Pull Requests

- Keep changes focused and explain user-visible behavior changes.
- Add or update tests for bug fixes and new behavior.
- Run the Go and frontend test suites before opening a pull request.
- Do not commit local databases, built binaries, `.env` files, or machine-specific compose overrides.

## Security

Do not open public issues for suspected vulnerabilities. Follow the process in [SECURITY.md](SECURITY.md).
