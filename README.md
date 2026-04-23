# ASCII Art Generator

A robust **Go-based CLI tool** that converts plain text into stylized ASCII art banners. It supports multiple banner styles and allows users to save the output directly to a file.

---

## Features

* **Custom Banners:** Load different ASCII font styles from the `banners/` directory.
* **File Output:** Use the `--output` flag to save your art to a specific file.
* **Newline Support:** Handles explicit `\n` sequences in input strings to create multi-line ASCII art.
* **Validation:** Ensures input characters fall within the supported printable ASCII range.

---

 ## Prerequisites

* **Go** (1.18 or higher recommended)
* A `banners/` directory in the root project folder containing `.txt` banner files (e.g., `standard.txt`, `shadow.txt`, `thinkertoy.txt`).

---

 ## Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd ascii-art-generator
   ```
2. Ensure your banner files are located in `./banners/*.txt`.

---

## Usage

The tool can be run in two primary modes: **Standard Mode** (printing a default banner) or **Output Mode** (specifying a file and a banner style).

 ### Standard Mode
To generate art using the default "standard" banner:
```bash
go run . "Hello World"
```

### Output Mode
To specify an output file and a specific banner style:
```bash
go run . --output=<fileName.txt> "Text to Convert" <bannerName>
```

**Example:**
```bash
go run . --output=myart.txt "Hello" shadow
```

---

 ## Project Structure

* `main.go`: The core logic for parsing flags, loading banner templates, and rendering the ASCII art.
* `banners/`: A directory containing the template files. Each character in these files is expected to be 8 lines high.

---

 ## How It Works

1.  **Loading:** The program reads the specified banner file from the `banners/` folder.
2.  **Parsing:** It splits the banner file into individual character blocks based on blank line delimiters.
3.  **Mapping:** It maps the input string characters to their corresponding 8-line blocks (using ASCII offset logic).
4.  **Rendering:** It constructs the art row-by-row (8 rows per line of text) to ensure characters align horizontally.
5.  **Output:** The final string is buffered and written to the designated output file (defaults to `banner.txt`).

---

 ## Troubleshooting

* **Character not supported:** Ensure your input string only contains printable ASCII characters.
* **Could not read banner file:** Double-check that the `banners/` directory exists and contains the `.txt` file matching your command argument.