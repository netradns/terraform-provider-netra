#!/usr/bin/env bash
# ============================================================
# Terraform Provider for Netra — Release & Commit Tool (macOS/Linux)
#
# Bash equivalent of release.ps1. Run from the
# terraform-provider-netra/ directory.
#
# Menu:
#   [1] Commit & Push  - save work to GitHub, no tag, no build
#   [2] Release Patch  - bump patch (x.y.Z+1), tag, push (triggers CI build)
#   [3] Release Minor  - bump minor (x.Y+1.0), tag, push (triggers CI build)
#   [4] Release Major  - bump major (X+1.0.0), tag, push (triggers CI build)
#   [5] Cancel
#
# On release (2-4): commits pending changes, tags vX.Y.Z, pushes commit + tag.
# GitHub Actions builds, signs, and publishes to the Terraform Registry.
#
# The version is read from the latest git tag (no VERSION/package.json file).
# Requirements: git on PATH. Run `chmod +x release.sh` once, then `./release.sh`.
# ============================================================

set -euo pipefail

if [ -t 1 ]; then
  C_CYAN=$'\033[36m'; C_YELLOW=$'\033[33m'; C_GREEN=$'\033[32m'
  C_RED=$'\033[31m'; C_GRAY=$'\033[90m'; C_WHITE=$'\033[37m'; C_RESET=$'\033[0m'
else
  C_CYAN=''; C_YELLOW=''; C_GREEN=''; C_RED=''; C_GRAY=''; C_WHITE=''; C_RESET=''
fi

# ---- Read current version from the latest git tag ---------------------------
latestTag="$(git describe --tags --abbrev=0 2>/dev/null || true)"
if [ -z "$latestTag" ]; then
  currentVersion="0.0.0"
else
  currentVersion="${latestTag#v}"
fi
IFS='.' read -r major minor patch <<< "$currentVersion"

echo ""
echo "${C_CYAN}========================================${C_RESET}"
echo "${C_CYAN}  Terraform Provider Netra — Dev Tool${C_RESET}"
echo "${C_CYAN}========================================${C_RESET}"
echo ""
echo -n "  Current version: "
echo "${C_YELLOW}v${currentVersion}${C_RESET}"
echo ""

status="$(git status --porcelain)"
if [ -n "$status" ]; then
  echo "${C_GRAY}  Uncommitted changes:${C_RESET}"
  while IFS= read -r line; do echo "${C_GRAY}    ${line}${C_RESET}"; done <<< "$status"
  echo ""
else
  echo "${C_GREEN}  No uncommitted changes.${C_RESET}"
  echo ""
fi

echo "${C_WHITE}  What would you like to do?${C_RESET}"
echo ""
echo "${C_WHITE}    [1] Commit & Push  (save work, no tag, no build)${C_RESET}"
echo "${C_GREEN}    [2] Release Patch  (tag + build)  -> v${major}.${minor}.$((patch + 1))${C_RESET}"
echo "${C_YELLOW}    [3] Release Minor  (tag + build)  -> v${major}.$((minor + 1)).0${C_RESET}"
echo "${C_RED}    [4] Release Major  (tag + build)  -> v$((major + 1)).0.0${C_RESET}"
echo "${C_GRAY}    [5] Cancel${C_RESET}"
echo ""

read -r -p "  Enter choice (1-5): " choice

case "$choice" in
  1)
    if [ -z "$status" ]; then
      echo ""
      echo "${C_GREEN}  Nothing to commit. You're all caught up.${C_RESET}"
      exit 0
    fi
    echo ""
    read -r -p "  Commit message: " commitMsg
    if [ -z "${commitMsg// }" ]; then
      echo "${C_RED}  Commit message is required. Exiting.${C_RESET}"; exit 1
    fi
    git add -A
    echo "${C_GREEN}  [1/3] Staged all changes${C_RESET}"
    git commit -m "$commitMsg"
    echo "${C_GREEN}  [2/3] Committed: ${commitMsg}${C_RESET}"
    git push
    echo "${C_GREEN}  [3/3] Pushed to GitHub${C_RESET}"
    echo ""
    echo "${C_CYAN}  Done! Changes pushed (no build triggered).${C_RESET}"
    echo ""
    exit 0
    ;;
  2) newVersion="${major}.${minor}.$((patch + 1))" ;;
  3) newVersion="${major}.$((minor + 1)).0" ;;
  4) newVersion="$((major + 1)).0.0" ;;
  5) echo "${C_GRAY}  Cancelled.${C_RESET}"; exit 0 ;;
  *) echo "${C_RED}  Invalid choice. Exiting.${C_RESET}"; exit 1 ;;
esac

echo ""
echo "${C_CYAN}  Releasing v${newVersion}...${C_RESET}"
echo ""

defaultMsg="Release v${newVersion}"
read -r -p "  Commit message (Enter for '${defaultMsg}'): " commitMsg
[ -z "${commitMsg// }" ] && commitMsg="$defaultMsg"

if [ -n "$status" ]; then
  git add -A
  echo "${C_GREEN}  [1/4] Staged all changes${C_RESET}"
  git commit -m "$commitMsg"
  echo "${C_GREEN}  [2/4] Committed: ${commitMsg}${C_RESET}"
else
  echo "${C_GRAY}  [1/4] No changes to stage (tagging only)${C_RESET}"
  echo "${C_GRAY}  [2/4] (skipped)${C_RESET}"
fi

git tag "v${newVersion}"
echo "${C_GREEN}  [3/4] Tagged v${newVersion}${C_RESET}"

git push
git push --tags
echo "${C_GREEN}  [4/4] Pushed to GitHub${C_RESET}"

echo ""
echo "${C_CYAN}========================================${C_RESET}"
echo "${C_CYAN}  Done! v${newVersion} released.${C_RESET}"
echo "${C_CYAN}========================================${C_RESET}"
echo ""
echo "${C_CYAN}  GitHub Actions will build and publish${C_RESET}"
echo "${C_CYAN}  to the Terraform Registry.${C_RESET}"
echo ""
