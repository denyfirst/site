# What the site is built from

The site's own code is free software under the GNU Affero General Public
License, version 3 ([`LICENSE`](../../LICENSE)). Its source is at
https://github.com/denyfirst/site, each release under its tag. It has no
third-party dependency. This is what its program carries besides, under which
licence, and that licence's text:

| What | Licence | Text |
|---|---|---|
| Go, its runtime and standard library | BSD-3-Clause | [go-LICENSE.txt](go-LICENSE.txt) |
| Schibsted Grotesk, the typeface of the pages | OFL-1.1 | [schibsted-grotesk-OFL.txt](../../internal/site/assets/schibsted-grotesk-OFL.txt) |

The program carries both texts and the site's own, and prints them:
`denyfirstd -licences`.

`licences_test.go` holds this table to what the program is built from and to
what it prints. Go's text is the one that came with the version in use, so a
licence that changes is read by a person first.
