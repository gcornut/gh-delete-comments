# gh-delete-comments

A GitHub CLI extension to interactively view and delete comments from a Pull Request.

## Features

- Fetches comments from a specific Pull Request.
- Renders comment bodies with markdown support in the terminal.
- Allows interactive selection to delete or skip comments.

## Prerequisites

- [GitHub CLI (gh)](https://cli.github.com/) installed and authenticated.
- [Go](https://go.dev/) (required for building/installing from source).

## Installation

### From Source (Local Development)

1. Clone this repository:
   ```bash
   git clone https://github.com/gcornut/gh-delete-comments.git
   cd gh-delete-comments
   ```

2. Install the extension locally using `gh`:
   ```bash
   gh extension install .
   ```

   This compiles the code and installs it as a `gh` extension.

### Remote Installation

Once the repository is public on GitHub, you can install it directly:

```bash
gh extension install gcornut/gh-delete-comments
```

## Usage

Run the extension using the `gh` command:

```bash
# If you are currently in a git repository with a checked-out PR branch:
gh delete-comments

# Or target a specific PR by URL or number:
gh delete-comments <PR-number>
gh delete-comments https://github.com/owner/repo/pull/123
```

### Interactive Controls

- **d**: Mark the current comment for deletion.
- **s** (or Enter): Skip the current comment.
- **q**: Quit the process (no deletions will be performed unless already confirmed in previous steps? *Correction: The code deletes in batch at the end, so quitting early cancels everything*).

## Building Manually

If you want to build the binary without installing it as an extension:

```bash
go build
```

You can then run the binary directly:

```bash
./gh-delete-comments [args]
```
