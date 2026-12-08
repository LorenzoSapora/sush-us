# Deploying

sush.us is served by nginx on a Ploi-managed server, behind Cloudflare. Ploi
deploys on every push to `master`; a daily cron rebuilds so dates and numbers
never freeze again. GitHub Actions only checks builds and pushes the mirrors.

```
push to master ──► Ploi: git pull + deploy/deploy.sh ──► go build ──► bin/sush build ──► public/
cron 04:00 daily ──► deploy/rebuild.sh ──────────────────────────────► bin/sush build ──► public/
push to master ──► Actions: build check + mirror to GitLab, Bitbucket
```

## One-time server setup

Ploi gives each site its own system user. sush.us runs on su-gepetto as `sush-eptyr`,
so the site directory is `/home/sush-eptyr/sush.us`. Everything below runs as that
user unless noted; if the site is ever recreated, Ploi picks a new user name, so
replace `sush-eptyr` throughout. (term-ops' `playbooks/sush-setup.yml` installs Go,
checks every step below and prints these values for the current user.)

### 1. Install Go (as root/sudo)

```sh
uname -m                                            # x86_64 → amd64, aarch64 → arm64
GO=$(curl -s 'https://go.dev/VERSION?m=text' | head -1)
curl -LO "https://go.dev/dl/${GO}.linux-amd64.tar.gz"   # or linux-arm64
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf "${GO}.linux-amd64.tar.gz"
/usr/local/go/bin/go version
```

The deploy script uses `/usr/local/go/bin` directly, so no PATH changes are needed.

### 2. GitHub token

Create a **fine-grained personal access token** on GitHub (Settings → Developer
settings → Fine-grained tokens):

- Repository access: **All repositories** (so the private repo count is included;
  if the site says "N public repositories" with no total, the token can't see them)
- Permissions: **Metadata: read-only** (the default; nothing else)
- Expiry: a year, with a calendar reminder

Then on the server:

```sh
cd /home/sush-eptyr/sush.us
printf 'GITHUB_TOKEN=github_pat_...\n' > .env
chmod 600 .env
```

`.env` is gitignored. Without a token the build still works, but shows only the
public repo count and no contribution calendar.

### 3. Web directory

Ploi → Site → Settings → **Web directory: `/public`**. This was already the
Jekyll output directory, so it may already be set.

### 4. Deploy script

Ploi → Site → Repository → Deploy script:

```sh
cd /home/sush-eptyr/sush.us
git pull origin master
bash deploy/deploy.sh
```

Make sure "Quick deploy" (deploy on push) is on for `master`.

### 5. Daily rebuild

Ploi → Server → Cron jobs, user `sush-eptyr`, frequency custom `0 2 * * *`:

```sh
bash /home/sush-eptyr/sush.us/deploy/rebuild.sh >> /home/sush-eptyr/sush-rebuild.log 2>&1
```

Ploi writes its cron jobs to `/etc/crontab` (with a user column), not to the user's own
crontab, so `crontab -l` as `sush-eptyr` shows nothing. That's expected.

### 6. nginx

Ploi → Site → Manage → Edit NGINX configuration. Merge in
[`deploy/nginx.conf`](../deploy/nginx.conf):

- the `map` goes at the top, outside `server {}`
- the headers, `error_page` lines and locations go inside `server {}`, replacing
  Ploi's default `location / { try_files … }`

Then run `sudo nginx -t` (Ploi tests on save) and check:

```sh
curl -sI https://sush.us | grep -i -E 'x-clacks|x-jellyfish'
curl -s https://sush.us | head            # the text edition
curl -s -o /dev/null -w '%{http_code}\n' https://sush.us/nope    # 404
curl -s -o /dev/null -w '%{http_code}\n' https://sush.us/glados/ # 418
```

### 7. Cloudflare

sush.us is in the second Cloudflare account. Request the certificate in Ploi with
**HTTP validation** (DNS/Cloudflare validation off): Ploi's Cloudflare integration uses
the first account's token and fails with "Unable to determine zone_id for sush.us".
HTTP validation works while the record is proxied too, because Cloudflare passes
`/.well-known/acme-challenge/` through. SSL/TLS mode: Full (strict).

The curl edition depends on the `User-Agent`. Cloudflare doesn't cache HTML by
default, so this works as-is. **If you ever add a "Cache Everything" rule**,
exclude `sush.us/*` HTML from it, or curl and browsers will be served each
other's cached copy.

## Mirrors

`.github/workflows/mirror.yml` pushes `master` to GitLab and Bitbucket. Add
repository secrets in GitHub → Settings → Secrets and variables → Actions:

| Secret | Value |
|---|---|
| `GITLAB_TOKEN` | GitLab personal access token, scope `write_repository` |
| `BITBUCKET_AUTH` | `username:api_token` (Atlassian API token with repository write scope) |

On GitLab, allow force-push to `master` (Settings → Repository → Protected
branches) or unprotect it. A mirror without its secret is skipped. Once they
run, the "last updated" dates on /git/ move from 2018 to today by themselves.

## Signed manifests (optional)

Every build writes `/manifest.txt` (SHA-256 of every file). If `.env` sets
`SUSH_SIGN_KEY=<key id>` and that key is in `sush-eptyr`'s GPG keyring, the
build also writes `/manifest.txt.asc`.

Use a **dedicated signing subkey** for this, never the primary key. A web server
is no place for the key behind your contact page's fingerprint.

## Rolling back

```sh
cd /home/sush-eptyr/sush.us && git checkout <commit> && bash deploy/deploy.sh
```

Then `git checkout master` before the next deploy.
