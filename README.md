# DDM — Auth

Authentication module for the Distributed Development Monolith (DDM) architecture.

This module is responsible for user authentication and the associated user data. It can be developed, tested, and versioned independently while being integrated into the main application.

## Features

- User management.
- User authentication (sign in).
- Independent module development and testing.
- Integration with shared infrastructure and utilities.

## Installation

```bash
go get github.com/ddm-architecture/go-auth@v0.1.0
```

To install the latest available version:

```bash
go get github.com/ddm-architecture/go-auth@latest
```

## Versioning

This module follows [Semantic Versioning](https://semver.org/).

To publish a new version:

```bash
git tag v0.1.0
```

Publish tags:

```bash
git push origin --tags
```

## Architecture

This repository is part of the Distributed Development Monolith (DDM) architecture.

Auth encapsulates authentication-related business logic and data access within an independent module, using shared infrastructure provided by the `go-shared` package.

Although developed and versioned independently, this module is integrated into the main application and executed as part of a single deployable monolith.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.