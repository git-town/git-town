# Downloader for Bitbucket Cloud golden test files

This tool maintains the golden files in `internal/forge/bitbucketcloud/testdata`
that are used to test the Bitbucket Cloud connector.

To run it:

```sh
make bitbucketcloud-golden-files
```

Then run `make unit-all` to verify the tests still pass.
