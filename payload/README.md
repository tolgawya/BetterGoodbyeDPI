# payload

At build time this folder must contain the **unmodified** x86_64 files of
[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) 0.2.3rc3:

| File | SHA-256 |
|---|---|
| `goodbyedpi.exe` | `8d412b094bb9c137ff25ba9a794d1122ecc84bb776debff6c249723a13cc31cd` |
| `WinDivert.dll` | `6110bfa44667405179c3e15e12af1b62037e447ed59b054b19042032995e6c7e` |
| `WinDivert64.sys` | `e69b5ba3f0cd6cfb2983e442636e7f0b342b61b15264b0328317d4559c82cf50` |

They are not committed to the repository. Run `scripts/fetch-goodbyedpi.sh` (or `.ps1`),
which downloads the official release and verifies these hashes. The build puts them in
the `goodbyedpi` folder of the release zip, next to `BetterGoodbyeDPI.exe`. The app checks the same
hashes (`internal/bundle/bundle.go`) before it installs them. The `licenses/` folder (committed) is
embedded in the exe and installed next to the binaries.

Source archive: `goodbyedpi-0.2.3rc3-2.zip` from the
[0.2.3rc3 release](https://github.com/ValdikSS/GoodbyeDPI/releases/tag/0.2.3rc3).
If the upstream files ever change, the fetch script stops with a hash mismatch.
Compare the new files with the official release before you update the hashes in both scripts and in `internal/bundle/bundle.go`.
