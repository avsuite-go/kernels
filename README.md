# kernels

This repository has fast building blocks for Go programs that work with video, pictures and sound. They use the vector instructions of the processor, and they need no C compiler.

[ffmpeg-go](https://github.com/avsuite-go/ffmpeg) and [PictureMagic](https://github.com/avsuite-go/picturemagic) are the source of this code. Now you can use it in your own programs.

**This is not an official project of FFmpeg, dav1d or ImageMagick.** Their authors do not make or endorse it.

## What you get

| Module | Use | Licence |
| --- | --- | --- |
| [base](base/README.md) | Write your own fast functions one time for all processors | MPL 2.0 |
| [ffmpeg](ffmpeg/README.md) | Video blocks, pixels and sound | LGPL 2.1 or later |
| [dav1d](dav1d/README.md) | Motion in video | BSD 2-clause |
| [magick](magick/README.md) | Blur, resize and layers for pictures | ImageMagick License |

## Why use it

- **Fast by default:** the program selects the best version for the processor when it starts.
- **Safe on all processors:** each function also has a version in plain Go.
- **Same results:** the tests compare all versions of each function.
- **Small:** each module is separate, so you get only the parts that you use.

## Status

The project is new, so the functions can still change.

## Get the full speed

A usual build contains the assembly code. This setting adds the vector code of Go, which makes more functions fast:

```sh
GOEXPERIMENT=simd go build
```

## Licence

Each module has its own licence. [LICENSING.md](LICENSING.md) tells you what you must do.

## More information

[DETAILS.md](DETAILS.md) has the technical information for developers.
