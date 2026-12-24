ANSImate was mostly prompted and then manually cleaned up and refactored by myself in November 2026, using a combination of Gemini 4 Argon, Gemini 3.8 Flash and neovim. The models used a number of resources and references created by humans and these are listed here.

## ANSImate references and citations

- **IBM PC BIOS ROM Fonts**
  - Extracted directly from **SeaVGABIOS**"
    `/usr/share/seavgabios/vgabios-stdvga.bin`, from the open-source [SeaBIOS](https://www.seabios.org/SeaVGABIOS.html) project)
  - Originates from the public domain [`fntcol16.zip`](https://github.com/dokkaebi-project/font-archive) collection compiled by Joseph Gil on Simtel.Net.
- **ANSI X3.64-1979 / ECMA-48:**
  - **Standard:** _Control Functions for Coded Character Sets_ ([ECMA-48 5th Edition](https://www.ecma-international.org/publications-and-standards/standards/ecma-48/)).
  - Defines the Control Sequence Introducer (`CSI`, `\x1b[`).
- **MS-DOS `ANSI.SYS` Technical Specification:**
  - [Wikipedia `ANSI.SYS` Escape Sequences](https://en.wikipedia.org/wiki/ANSI.SYS#Escape_sequences)
  - [Microsoft MS-DOS Reference Archive](https://www.pcjs.org/documents/books/mspl13/msdos/)
  - [FreeDOS `NANSI.SYS`](https://gitlab.com/FreeDOS/drivers/nansi)
- **SAUCE (Standard Architecture for Universal Comment Extensions):**
  - **Specification:** SAUCE v00.5 (November, 2013) by Tasmaniac and ACiD Productions
  - [SAUCE specification](https://www.acid.org/info/sauce/sauce.htm)
  - **Cross-reference:** [bengarrett/sauce](https://github.com/bengarrett/sauce)
- **Google WebP Container Specification:**
  - [WebP Container Specification (RIFF Container)](https://developers.google.com/speed/webp/docs/riff_container)
- [**`AnsiLove/C`**](https://github.com/ansilove/ansilove) _(Stefan Vogt, Brian Cassidy, Frederic Cambus)_:
  - Referenced conceptually for standard 80×25 VGA character grid rendering and CP437 font bit blitting conventions.
- **[DOSBox](https://www.dosbox.com/) and [FreeDOS](https://freedos.org/)**:
  - Consulted for historical `ANSI.SYS` driver escape sequence specifications and ROM BIOS font definitions.

### Sibling Packages

- [**`github.com/bengarrett/sauce`**](https://github.com/bengarrett/sauce):
  - Referenced for exact SAUCE record byte offsets, data type definitions (`DataType 1`), and file type values (`FileType 2`).
- [**`github.com/bengarrett/ansibump`**](https://github.com/bengarrett/ansibump):
  - Referenced for ANSI parsing conventions.

## Amiga ANSI and Topaz ANSI

- [**Amiga ROM Kernel Reference Manual — Console Device**](https://wiki.amigaos.net/wiki/Console_Device):
  - Used for how the Amiga console handles text offsets, screen margins, page height, line width, cursor visibility, and escape sequences.
- [**`libansilove`**](https://github.com/ansilove/libansilove):
  - Provided the Amiga Topaz 1200+ bitmap font table used to build `font_topaz_8x8.bin`.
- **TopazPlus A1200 remake** by dMG/t!s^dS!:
  - The classic Amiga Topaz font remake that `topaz_1200_plus` is based on.
- **`golang.org/x/text/encoding/charmap`**:
  - Used to map Amiga Latin-1 characters to matching PC characters when needed.
