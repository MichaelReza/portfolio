
if ! command -v brew &> /dev/null; then
  echo "homebrew not installed — installing homebrew now"
  export HOMEBREW_NO_INSTALL_FROM_API=1
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
fi

if ! command -v actionlint &> /dev/null; then
  brew install actionlint
else
  brew upgrade actionlint
fi

if ! command -v gh &> /dev/null; then
  brew install gh
else
  brew upgrade gh
fi