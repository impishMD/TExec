# Third-Party Licenses

This inventory covers Go modules used by the CLI and server, production npm dependencies and the bundled Swagger UI distribution. It excludes operating system packages and separately installed automation tools.

## Helm chart

The TExec chart is based on [Semaphore UI Charts 16.2.2](https://github.com/semaphoreui/charts/tree/92a563854accec1175a5e0cd48e8cd6219567d65/stable/semaphore),
licensed under Apache-2.0. The complete license and copyright notice are included
in the chart package as `LICENSE` and `NOTICE`.

## Summary

| Ecosystem | Components |
|-----------|------------|
| Go (backend) | 88 |
| npm (frontend) | 61 |

### License distribution

| License | Count |
|---------|-------|
| MIT | 80 |
| Apache-2.0 | 34 |
| BSD-3-Clause | 27 |
| BSD-2-Clause | 3 |
| MPL-2.0 | 2 |
| MIT AND Apache-2.0 | 1 |
| PSF-2.0 | 1 |
| ISC | 1 |

## Go Backend Dependencies

The module list is based on `go list -deps ./cli` and `go.mod`.

| Component | Version(s) | License | Source |
|-----------|------------|---------|--------|
| `dario.cat/mergo` | v1.0.2 | BSD-3-Clause | [link](https://github.com/imdario/mergo/blob/v1.0.2/LICENSE) |
| `filippo.io/edwards25519` | v1.2.0 | BSD-3-Clause | [link](https://github.com/FiloSottile/edwards25519/blob/v1.2.0/LICENSE) |
| `github.com/Azure/go-ntlmssp` | v0.1.1 | MIT | [link](https://github.com/Azure/go-ntlmssp/blob/v0.1.1/LICENSE) |
| `github.com/Masterminds/squirrel` | v1.5.4 | MIT | [link](https://github.com/Masterminds/squirrel/blob/v1.5.4/LICENSE) |
| `github.com/ProtonMail/go-crypto` | v1.5.2 | BSD-3-Clause | [link](https://github.com/ProtonMail/go-crypto/blob/v1.5.2/LICENSE) |
| `github.com/beorn7/perks` | v1.0.1 | MIT | [link](https://pkg.go.dev/github.com/beorn7/perks@v1.0.1?tab=licenses) |
| `github.com/boombuler/barcode` | v1.1.1 | MIT | [link](https://github.com/boombuler/barcode/blob/v1.1.1/LICENSE) |
| `github.com/cespare/xxhash/v2` | v2.3.0 | MIT | [link](https://pkg.go.dev/github.com/cespare/xxhash/v2@v2.3.0?tab=licenses) |
| `github.com/cloudflare/circl` | v1.6.5 | BSD-3-Clause | [link](https://github.com/cloudflare/circl/blob/v1.6.5/LICENSE) |
| `github.com/containerd/errdefs` | v1.0.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/containerd/errdefs@v1.0.0?tab=licenses) |
| `github.com/containerd/errdefs/pkg` | v0.3.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/containerd/errdefs/pkg@v0.3.0?tab=licenses) |
| `github.com/coreos/go-oidc/v3` | v3.22.0 | Apache-2.0 | [link](https://github.com/coreos/go-oidc/blob/v3.22.0/LICENSE) |
| `github.com/creack/pty` | v1.1.24 | MIT | [link](https://github.com/creack/pty/blob/v1.1.24/LICENSE) |
| `github.com/cyphar/filepath-securejoin` | v0.7.0 | MPL-2.0 | [link](https://github.com/cyphar/filepath-securejoin/blob/v0.7.0/COPYING.md) |
| `github.com/distribution/reference` | v0.6.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/distribution/reference@v0.6.0?tab=licenses) |
| `github.com/docker/go-connections` | v0.8.2 | Apache-2.0 | [link](https://pkg.go.dev/github.com/docker/go-connections@v0.8.2?tab=licenses) |
| `github.com/docker/go-units` | v0.5.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/docker/go-units@v0.5.0?tab=licenses) |
| `github.com/dustin/go-humanize` | v1.1.0 | MIT | [link](https://github.com/dustin/go-humanize/blob/v1.1.0/LICENSE) |
| `github.com/emirpasic/gods` | v1.18.1 | BSD-2-Clause | [link](https://github.com/emirpasic/gods/blob/v1.18.1/LICENSE) |
| `github.com/felixge/httpsnoop` | v1.1.0 | MIT | [link](https://github.com/felixge/httpsnoop/blob/v1.1.0/LICENSE.txt) |
| `github.com/go-asn1-ber/asn1-ber` | v1.5.8 | MIT | [link](https://github.com/go-asn1-ber/asn1-ber/blob/29230038a667/LICENSE) |
| `github.com/go-git/gcfg` | v1.5.1-0.20230307220236-3a3c6141e376 | BSD-3-Clause | [link](https://github.com/go-git/gcfg/blob/3a3c6141e376/LICENSE) |
| `github.com/go-git/go-billy/v5` | v5.9.2 | Apache-2.0 | [link](https://github.com/go-git/go-billy/blob/v5.9.2/LICENSE) |
| `github.com/go-git/go-git/v5` | v5.19.4 | Apache-2.0 | [link](https://github.com/go-git/go-git/blob/v5.19.4/LICENSE) |
| `github.com/go-gorp/gorp/v3` | v3.1.0 | MIT | [link](https://github.com/go-gorp/gorp/blob/v3.1.0/LICENSE) |
| `github.com/go-jose/go-jose/v4` | v4.1.9 | Apache-2.0 | [link](https://github.com/go-jose/go-jose/blob/v4.1.9/LICENSE) |
| `github.com/go-ldap/ldap/v3` | v3.4.15 | MIT | [link](https://github.com/go-ldap/ldap/blob/v3.4.15/v3/LICENSE) |
| `github.com/go-logr/logr` | v1.4.4 | Apache-2.0 | [link](https://pkg.go.dev/github.com/go-logr/logr@v1.4.4?tab=licenses) |
| `github.com/go-logr/stdr` | v1.2.2 | Apache-2.0 | [link](https://pkg.go.dev/github.com/go-logr/stdr@v1.2.2?tab=licenses) |
| `github.com/go-sql-driver/mysql` | v1.11.0 | MPL-2.0 | [link](https://github.com/go-sql-driver/mysql/blob/v1.11.0/LICENSE) |
| `github.com/golang/groupcache` | v0.0.0-20241129210726-2c02b8208cf8 | Apache-2.0 | [link](https://github.com/golang/groupcache/blob/2c02b8208cf8/LICENSE) |
| `github.com/google/go-github/v93` | v93.0.0 | BSD-3-Clause | [link](https://pkg.go.dev/github.com/google/go-github/v93@v93.0.0?tab=licenses) |
| `github.com/google/go-querystring` | v1.2.0 | BSD-3-Clause | [link](https://github.com/google/go-querystring/blob/v1.2.0/LICENSE) |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause | [link](https://github.com/google/uuid/blob/v1.6.0/LICENSE) |
| `github.com/gorilla/handlers` | v1.5.2 | BSD-3-Clause | [link](https://github.com/gorilla/handlers/blob/v1.5.2/LICENSE) |
| `github.com/gorilla/mux` | v1.8.1 | BSD-3-Clause | [link](https://github.com/gorilla/mux/blob/v1.8.1/LICENSE) |
| `github.com/gorilla/securecookie` | v1.1.2 | BSD-3-Clause | [link](https://github.com/gorilla/securecookie/blob/v1.1.2/LICENSE) |
| `github.com/gorilla/websocket` | v1.5.4-0.20250319132907-e064f32e3674 | BSD-2-Clause | [link](https://github.com/gorilla/websocket/blob/e064f32e3674/LICENSE) |
| `github.com/jbenet/go-context` | v0.0.0-20150711004518-d14ea06fba99 | MIT | [link](https://github.com/jbenet/go-context/blob/d14ea06fba99/LICENSE) |
| `github.com/kevinburke/ssh_config` | v1.6.0 | MIT | [link](https://github.com/kevinburke/ssh_config/blob/v1.6.0/LICENSE) |
| `github.com/lann/builder` | v0.0.0-20180802200727-47ae307949d0 | MIT | [link](https://github.com/lann/builder/blob/47ae307949d0/LICENSE) |
| `github.com/lann/ps` | v0.0.0-20150810152359-62de8c46ede0 | MIT | [link](https://github.com/lann/ps/blob/62de8c46ede0/LICENSE) |
| `github.com/lib/pq` | v1.12.3 | MIT | [link](https://github.com/lib/pq/blob/v1.12.3/LICENSE) |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT | [link](https://github.com/mattn/go-isatty/blob/v0.0.24/LICENSE) |
| `github.com/mdp/qrterminal/v3` | v3.2.1 | MIT | [link](https://github.com/mdp/qrterminal/blob/v3.2.1/LICENSE) |
| `github.com/moby/docker-image-spec` | v1.3.1 | Apache-2.0 | [link](https://pkg.go.dev/github.com/moby/docker-image-spec@v1.3.1?tab=licenses) |
| `github.com/moby/moby/api` | v1.57.1 | Apache-2.0 | [link](https://pkg.go.dev/github.com/moby/moby/api@v1.57.1?tab=licenses) |
| `github.com/moby/moby/client` | v0.6.4 | Apache-2.0 | [link](https://pkg.go.dev/github.com/moby/moby/client@v0.6.4?tab=licenses) |
| `github.com/munnerz/goautoneg` | v0.0.0-20191010083416-a7dc8b61c822 | BSD-3-Clause | [link](https://pkg.go.dev/github.com/munnerz/goautoneg@v0.0.0-20191010083416-a7dc8b61c822?tab=licenses) |
| `github.com/ncruces/go-strftime` | v1.2.1 | MIT | [link](https://github.com/ncruces/go-strftime/blob/v1.2.1/LICENSE) |
| `github.com/opencontainers/go-digest` | v1.0.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/opencontainers/go-digest@v1.0.0?tab=licenses) |
| `github.com/opencontainers/image-spec` | v1.1.1 | Apache-2.0 | [link](https://pkg.go.dev/github.com/opencontainers/image-spec@v1.1.1?tab=licenses) |
| `github.com/pandatix/go-abnf` | v0.5.5 | MIT | [link](https://pkg.go.dev/github.com/pandatix/go-abnf@v0.5.5?tab=licenses) |
| `github.com/pjbgf/sha1cd` | v0.8.0 | Apache-2.0 | [link](https://github.com/pjbgf/sha1cd/blob/v0.8.0/LICENSE) |
| `github.com/pquerna/otp` | v1.5.0 | Apache-2.0 | [link](https://github.com/pquerna/otp/blob/v1.5.0/LICENSE) |
| `github.com/prometheus/client_golang` | v1.25.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/prometheus/client_golang@v1.25.0?tab=licenses) |
| `github.com/prometheus/client_model` | v0.6.3 | Apache-2.0 | [link](https://pkg.go.dev/github.com/prometheus/client_model@v0.6.3?tab=licenses) |
| `github.com/prometheus/common` | v0.74.0 | Apache-2.0 | [link](https://pkg.go.dev/github.com/prometheus/common@v0.74.0?tab=licenses) |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause | [link](https://github.com/remyoudompheng/bigfft/blob/24d4a6f8daec/LICENSE) |
| `github.com/robfig/cron/v3` | v3.0.1 | MIT | [link](https://github.com/robfig/cron/blob/v3.0.1/LICENSE) |
| `github.com/sergi/go-diff` | v1.4.5 | MIT | [link](https://github.com/sergi/go-diff/blob/v1.4.5/LICENSE) |
| `github.com/sirupsen/logrus` | v1.10.2 | MIT | [link](https://github.com/sirupsen/logrus/blob/v1.10.2/LICENSE) |
| `github.com/skeema/knownhosts` | v1.3.3 | Apache-2.0 | [link](https://github.com/skeema/knownhosts/blob/v1.3.3/LICENSE) |
| `github.com/spf13/cobra` | v1.10.2 | Apache-2.0 | [link](https://github.com/spf13/cobra/blob/v1.10.2/LICENSE.txt) |
| `github.com/spf13/pflag` | v1.1.0 | BSD-3-Clause | [link](https://github.com/spf13/pflag/blob/v1.1.0/LICENSE) |
| `github.com/thedevsaddam/gojsonq/v2` | v2.5.2 | MIT | [link](https://github.com/thedevsaddam/gojsonq/blob/v2.5.2/LICENSE.md) |
| `github.com/xanzy/ssh-agent` | v0.3.3 | Apache-2.0 | [link](https://github.com/xanzy/ssh-agent/blob/v0.3.3/LICENSE) |
| `go.opentelemetry.io/auto/sdk` | v1.2.2 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/auto/sdk@v1.2.2?tab=licenses) |
| `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` | v0.73.0 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp@v0.73.0?tab=licenses) |
| `go.opentelemetry.io/otel` | v1.48.0 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/otel@v1.48.0?tab=licenses) |
| `go.opentelemetry.io/otel/log` | v1.48.0 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/otel/log@v1.48.0?tab=licenses) |
| `go.opentelemetry.io/otel/metric` | v1.48.0 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/otel/metric@v1.48.0?tab=licenses) |
| `go.opentelemetry.io/otel/trace` | v1.48.0 | Apache-2.0 | [link](https://pkg.go.dev/go.opentelemetry.io/otel/trace@v1.48.0?tab=licenses) |
| `go.yaml.in/yaml/v3` | v3.0.6 | MIT AND Apache-2.0 | [link](https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.6?tab=licenses) |
| `golang.org/x/crypto` | v0.61.0 | BSD-3-Clause | [link](https://cs.opensource.google/go/x/crypto/+/v0.61.0:LICENSE) |
| `golang.org/x/mod` | v0.44.0 | BSD-3-Clause | [link](https://pkg.go.dev/golang.org/x/mod@v0.44.0?tab=licenses) |
| `golang.org/x/net` | v0.65.0 | BSD-3-Clause | [link](https://cs.opensource.google/go/x/net/+/v0.65.0:LICENSE) |
| `golang.org/x/oauth2` | v0.38.0 | BSD-3-Clause | [link](https://cs.opensource.google/go/x/oauth2/+/v0.38.0:LICENSE) |
| `golang.org/x/sys` | v0.51.0 | BSD-3-Clause | [link](https://cs.opensource.google/go/x/sys/+/v0.51.0:LICENSE) |
| `golang.org/x/term` | v0.49.0 | BSD-3-Clause | [link](https://cs.opensource.google/go/x/term/+/v0.49.0:LICENSE) |
| `google.golang.org/protobuf` | v1.36.12 | BSD-3-Clause | [link](https://pkg.go.dev/google.golang.org/protobuf@v1.36.12?tab=licenses) |
| `gopkg.in/natefinch/lumberjack.v2` | v2.2.1 | MIT | [link](https://github.com/natefinch/lumberjack/blob/v2.2.1/LICENSE) |
| `gopkg.in/warnings.v0` | v0.1.2 | BSD-2-Clause | [link](https://github.com/go-warnings/warnings/blob/v0.1.2/LICENSE) |
| `modernc.org/libc` | v1.83.2 | MIT | [link](https://gitlab.com/cznic/libc/blob/v1.83.2/LICENSE-3RD-PARTY.md) |
| `modernc.org/mathutil` | v1.7.1 | BSD-3-Clause | [link](https://gitlab.com/cznic/mathutil/-/blob/master/LICENSE) |
| `modernc.org/memory` | v1.13.2 | BSD-3-Clause | [link](https://gitlab.com/cznic/memory/blob/v1.13.2/LICENSE-GO) |
| `modernc.org/sqlite` | v1.64.0 | BSD-3-Clause | [link](https://gitlab.com/cznic/sqlite/blob/v1.64.0/LICENSE) |
| `rsc.io/qr` | v0.2.0 | BSD-3-Clause | [link](https://github.com/rsc/qr/blob/v0.2.0/LICENSE) |

## Frontend Dependencies (npm)

The package list is based on `web/package-lock.json`. The build also copies Swagger UI's license and notices to the Swagger directory.

| Component | Version(s) | License | Source |
|-----------|------------|---------|--------|
| `@babel/helper-string-parser` | 7.29.17 | MIT | [link](https://github.com/babel/babel) |
| `@babel/helper-validator-identifier` | 7.29.17 | MIT | [link](https://github.com/babel/babel) |
| `@babel/parser` | 7.29.19 | MIT | [link](https://github.com/babel/babel) |
| `@babel/types` | 7.29.18 | MIT | [link](https://github.com/babel/babel) |
| `@kurkle/color` | 0.6.6 | MIT | [link](https://www.npmjs.com/package/@kurkle/color/v/0.6.6) |
| `@mdi/font` | 7.4.47 | Apache-2.0 | [link](https://github.com/Templarian/MaterialDesign-Webfont) |
| `@vue/compiler-sfc` | 2.7.16 | MIT | — |
| `agent-base` | 6.0.2 | MIT | [link](https://www.npmjs.com/package/agent-base/v/6.0.2) |
| `ansi_up` | 6.0.6 | MIT | [link](https://github.com/drudru/ansi_up) |
| `argparse` | 3.0.4 | PSF-2.0 | [link](https://www.npmjs.com/package/argparse/v/3.0.4) |
| `asynckit` | 0.4.0 | MIT | [link](https://github.com/alexindigo/asynckit) |
| `axios` | 1.22.0 | MIT | [link](https://github.com/axios/axios) |
| `call-bind-apply-helpers` | 1.0.2 | MIT | [link](https://github.com/ljharb/call-bind-apply-helpers) |
| `chart.js` | 4.6.3 | MIT | [link](https://github.com/chartjs/Chart.js) |
| `codemirror` | 5.65.21 | MIT | [link](https://github.com/codemirror/CodeMirror) |
| `combined-stream` | 1.0.8 | MIT | [link](https://github.com/felixge/node-combined-stream) |
| `core-js` | 3.51.0 | MIT | [link](https://github.com/zloirock/core-js) |
| `cron-parser` | 5.10.7 | MIT | [link](https://github.com/harrisiirak/cron-parser) |
| `csstype` | 3.2.4 | MIT | [link](https://github.com/frenic/csstype) |
| `dayjs` | 1.11.23 | MIT | [link](https://github.com/iamkun/dayjs) |
| `debug` | 4.4.3 | MIT | [link](https://www.npmjs.com/package/debug/v/4.4.3) |
| `delayed-stream` | 1.0.0 | MIT | [link](https://github.com/felixge/node-delayed-stream) |
| `diff-match-patch` | 1.0.5 | Apache-2.0 | [link](https://github.com/JackuB/diff-match-patch) |
| `drawflow` | 0.0.60 | MIT | [link](https://www.npmjs.com/package/drawflow/v/0.0.60) |
| `dunder-proto` | 1.0.1 | MIT | [link](https://github.com/es-shims/dunder-proto) |
| `es-define-property` | 1.0.1 | MIT | [link](https://github.com/ljharb/es-define-property) |
| `es-errors` | 1.3.0 | MIT | [link](https://github.com/ljharb/es-errors) |
| `es-object-atoms` | 1.1.2 | MIT | [link](https://github.com/ljharb/es-object-atoms) |
| `es-set-tostringtag` | 2.1.0 | MIT | [link](https://github.com/es-shims/es-set-tostringtag) |
| `follow-redirects` | 1.16.3 | MIT | [link](https://github.com/follow-redirects/follow-redirects) |
| `form-data` | 4.0.7 | MIT | [link](https://github.com/form-data/form-data) |
| `function-bind` | 1.1.2 | MIT | [link](https://github.com/Raynos/function-bind) |
| `get-intrinsic` | 1.3.0 | MIT | [link](https://github.com/ljharb/get-intrinsic) |
| `get-proto` | 1.0.1 | MIT | [link](https://github.com/ljharb/get-proto) |
| `gopd` | 1.2.0 | MIT | [link](https://github.com/ljharb/gopd) |
| `has-symbols` | 1.1.0 | MIT | [link](https://github.com/inspect-js/has-symbols) |
| `has-tostringtag` | 1.0.2 | MIT | [link](https://github.com/inspect-js/has-tostringtag) |
| `hasown` | 2.0.4 | MIT | [link](https://github.com/inspect-js/hasOwn) |
| `https-proxy-agent` | 5.0.1 | MIT | [link](https://www.npmjs.com/package/https-proxy-agent/v/5.0.1) |
| `js-yaml` | 5.6.0 | MIT | [link](https://www.npmjs.com/package/js-yaml/v/5.6.0) |
| `luxon` | 3.7.2 | MIT | [link](https://github.com/moment/luxon) |
| `math-intrinsics` | 1.1.0 | MIT | [link](https://github.com/es-shims/math-intrinsics) |
| `mime-db` | 1.52.0 | MIT | [link](https://github.com/jshttp/mime-db) |
| `mime-types` | 2.1.35 | MIT | [link](https://github.com/jshttp/mime-types) |
| `ms` | 2.1.3 | MIT | [link](https://www.npmjs.com/package/ms/v/2.1.3) |
| `nanoid` | 3.3.20 | MIT | [link](https://github.com/ai/nanoid) |
| `picocolors` | 1.1.1 | ISC | [link](https://github.com/alexeyraspopov/picocolors) |
| `postcss` | 8.5.35 | MIT | [link](https://github.com/postcss/postcss) |
| `prettier` | 2.8.8 | MIT | [link](https://github.com/prettier/prettier) |
| `sortablejs` | 1.10.2 | MIT | [link](https://github.com/SortableJS/Sortable) |
| `source-map` | 0.6.1 | BSD-3-Clause | [link](https://github.com/mozilla/source-map) |
| `source-map-js` | 1.3.0 | BSD-3-Clause | [link](https://github.com/7rulnik/source-map-js) |
| `swagger-ui-dist` | 5.36.0 | Apache-2.0 | [link](https://www.npmjs.com/package/swagger-ui-dist/v/5.36.0) |
| `vue` | 2.7.16 | MIT | [link](https://github.com/vuejs/vue) |
| `vue-chartjs` | 5.3.7 | MIT | [link](https://github.com/apertureless/vue-chartjs) |
| `vue-codemirror` | 4.0.6 | MIT | [link](https://github.com/surmon-china/vue-codemirror) |
| `vue-i18n` | 8.28.2 | MIT | [link](https://github.com/kazupon/vue-i18n) |
| `vue-router` | 3.6.5 | MIT | [link](https://github.com/vuejs/vue-router) |
| `vue-virtual-scroll-list` | 2.3.5 | MIT | [link](https://github.com/tangbc/vue-virtual-scroll-list) |
| `vuedraggable` | 2.24.3 | MIT | [link](https://github.com/SortableJS/Vue.Draggable) |
| `vuetify` | 2.7.2 | MIT | [link](https://github.com/vuetifyjs/vuetify) |

---

## License texts

See the linked upstream projects for license texts. Swagger UI's LICENSE and NOTICE files ship alongside its assets.

If you believe a component is missing from this list or incorrectly attributed, please open an issue at https://github.com/impishMD/TExec/issues.
