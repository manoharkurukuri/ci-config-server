#!/bin/sh
set -eu
: "${IMAGE_TAG:?Missing image tag}"
: "${GITOPS_TOKEN:?Missing GitOps token}"
: "${GITOPS_REPOSITORY:?Missing GitOps repo}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GIT_TERMINAL_PROMPT=0
export GIT_ASKPASS="$work/askpass"
cat > "$GIT_ASKPASS" <<'ASKPASS'
#!/bin/sh
case "$1" in
  *Username*) printf '%s\n' x-access-token ;;
  *Password*) printf '%s\n' "$GITOPS_TOKEN" ;;
  *) exit 1 ;;
esac
ASKPASS
chmod 700 "$GIT_ASKPASS"
# Helm is installed in the temporary directory; verify the published checksum.
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; *) exit 1 ;; esac
archive="helm-v3.19.0-linux-$arch.tar.gz"
(cd "$work"; curl -fsSLO "https://get.helm.sh/$archive"; curl -fsSLO "https://get.helm.sh/$archive.sha256sum"; expected=$(awk 'NR==1 {print $1}' "$archive.sha256sum"); printf '%s  %s\n' "$expected" "$archive" | sha256sum -c -; tar -xzf "$archive")
helm="$work/linux-$arch/helm"
git clone --branch main "https://github.com/$GITOPS_REPOSITORY.git" "$work/repo"
cd "$work/repo"
git config user.name 'woodpecker-ci'
git config user.email 'woodpecker-ci@users.noreply.github.com'
chart=helm-notes-app
front="$chart/environments/dev/frontend.yaml"
back="$chart/environments/dev/backend.yaml"
test -f "$front" && test -f "$back"
delay=10
for attempt in 1 2 3 4 5; do
  # Refresh before each attempt so lint/template always validate the candidate.
  if git fetch origin main; then
    git reset --hard origin/main
    yq -e '.frontend.image | has("tag")' "$front" >/dev/null
    yq -i '.frontend.image.tag = strenv(IMAGE_TAG)' "$front"
    "$helm" lint "$chart" --strict -f "$front" -f "$back"
    "$helm" template fullstack "$chart" --namespace devops-app -f "$front" -f "$back" >/dev/null
    git add "$front"
    if git diff --cached --quiet; then echo 'No image tag change'; exit 0; fi
    git commit -m "ci: deploy frontend image $IMAGE_TAG"
    if git push origin HEAD:main; then exit 0; fi
  fi
  if [ "$attempt" -lt 5 ]; then sleep "$delay"; delay=$((delay * 2)); fi
done
echo 'Unable to push Helm update after 5 attempts' >&2
exit 1
