# git-profile-switcher

A **CLI tool to switch between multiple Git profiles** easily, built with **Go**.

## Features

- Switch between Git profiles (user.name, user.email, and more) from a single command
- Cobra CLI + Viper configuration
- Watchable config with fsnotify

## Tech Stack

- Go 1.25
- Cobra (CLI), Viper (config), fsnotify

## Installation

From source (requires Go 1.25+):

```bash
git clone https://github.com/maybeenang/git-profile-switcher.git
cd git-profile-switcher
go build -o git-profile-switcher
```

Move the binary somewhere on your `PATH`.

## Usage

See `--help` for the current command set:

```bash
git-profile-switcher --help
```

Profiles are managed through the tool's config file (Viper supported formats such as TOML/YAML/JSON).

## Project Structure

```
├── cmd/            # Cobra commands
├── internal/       # App logic
└── go.mod
```

## License

No license declared.
