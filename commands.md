# Commands for this repo

```bash
make              # resume.md -> se_resume.html, .pdf, .png (fails if the PDF is over 1 page)
make html         # HTML only, for a quick look in the browser
open se_resume.pdf
```

The PNG used to be made with `convert -density 300 ./se_resume.pdf -quality 100 se_resume.png`. That command needs Ghostscript; the build now uses `pdftoppm -r 300` from poppler.
