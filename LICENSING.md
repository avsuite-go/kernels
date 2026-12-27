# Licensing

Each directory with kernels is a separate Go module with its own licence. There is no licence for the repository as a whole. Import only the modules that you need.

| Module | Origin | Licence | Text |
| --- | --- | --- | --- |
| `base` | Written for this project | MPL 2.0 | [base/LICENSE](base/LICENSE) |
| `dav1d` | dav1d | BSD 2-clause | [dav1d/LICENSE](dav1d/LICENSE), [dav1d/PATENTS](dav1d/PATENTS) |
| `ffmpeg` | FFmpeg | LGPL 2.1 or later | [ffmpeg/LICENSE](ffmpeg/LICENSE) |
| `magick` | ImageMagick | ImageMagick License | [magick/LICENSE](magick/LICENSE), [magick/NOTICE](magick/NOTICE) |
| `tools` | Programs for development. No other module contains them. | MIT | [tools/LICENSE](tools/LICENSE) |

The files outside these modules, such as the scripts and the CI configuration, have the same licence as `tools`.

## If you distribute a program

- **With `base`:** your own source code can stay closed. If you change a file of `base`, make the changed file available under the MPL 2.0. You can use `base` in programs with the GPL, the LGPL or the AGPL.
- **With `dav1d`:** include its copyright notice and its licence text.
- **With `ffmpeg`:** your own source code can stay closed. But Go puts all code in one program file, so you must let your users link your program again with a changed copy of the module. For example, supply your object files or your source code. Refer to section 6 of the LGPL.
- **With `magick`:** include its licence text and the file `NOTICE`.

The module `ffmpeg` imports `base` and `dav1d`, and the modules `dav1d` and `magick` can import `base`. Thus the conditions of these modules also apply.

Codecs such as HEVC can have patents in some countries. These licences do not give you rights to those patents.

This page is a summary and not legal advice. The licence texts have priority.

## If you contribute

- Keep the original copyright notice in each file that you port.
- Add a line with the path of the original file and the version of the project.
- Put a port in the module that has the licence of its original. Do not put a port in `base`.
- Do not add code with the GPL or the AGPL. It adds conditions to all programs that import the module.
- Add each new module to the table on this page, and to `permitted` in `tools/cmd/modcheck`.
