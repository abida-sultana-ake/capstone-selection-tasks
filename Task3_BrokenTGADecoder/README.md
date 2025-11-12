# README – Broken TGA Decoder (Fixed Code)

## 1. What were the real bugs you found and how did you fix them?

**Bug 1 – Wrong Endianness:**  
The code used `binary.BigEndian` to read the TGA header, but the TGA format uses **Little Endian**.  
Fixed by changing it to `binary.LittleEndian`.

**Bug 2 – Missing TGA Test File:**  
The program failed with "file not found" because no `.tga` file existed.  
Fixed by creating a valid 2x2 uncompressed 24-bit TGA file named `test_uncompressed.tga`.

**Bug 3 – Incorrect Pixel Data Reading:**  
The pixel data wasn’t being read properly.  
Fixed by correctly calculating pixel count and reading all bytes based on width × height × pixel depth.

---

## 2. What "garbage" code did you identify, and why did you remove it?

- **SHA1 Hash Check Function (`verifyHeaderIntegrity`)** for irrelevant to TGA decoding, removed for clarity.
- **Unused Imports (`bytes`, `crypto/sha1`)** for only used by the removed hash code deleted.
- **Fake Footer Struct (`TGAFooter`)** for not part of basic TGA decoding, removed to simplify logic.

These parts were distractions, not functional bugs, so removing them made the code cleaner and easier to understand.

---

## 3. How did you find the real bugs?

- Debugging by execution , I ran the code and observed actual error messages (EOF, file not found).
- Checking TGA specification, I verified correct endianness and pixel data layout from TGA format documentation.
- Incremental testing, I created a minimal `.tga` file, printed header values, and validated correct decoding step by step.

---

The final code now successfully reads a 24-bit uncompressed `.tga` file and parses header and pixel data without errors.
