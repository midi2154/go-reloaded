

# 📌 Project Overview

You must build a **text completion/editing/auto-correction tool in Go**.

The program:

1. Takes **two command-line arguments**:

   * `input file` (text to modify)
   * `output file` (where modified text will be saved)

2. Reads the input file

3. Applies specific transformation rules

4. Writes the final result to the output file

You’ll also:

* Reuse functions from previous projects
* Follow good coding practices
* Create your own test cases
* Participate in peer auditing (you’ll review other students’ work)

---

# 🛠 Core Functional Requirements

Your program must detect and modify specific patterns in the text.

---

## 1️⃣ Number Conversions

### `(hex)`

* Convert the **previous word** (hexadecimal number) to decimal.
* Remove `(hex)` from output.

Example:

```
"1E (hex) files"
→ "30 files"
```

---

### `(bin)`

* Convert the **previous word** (binary number) to decimal.
* Remove `(bin)`.

Example:

```
"10 (bin) years"
→ "2 years"
```

---

## 2️⃣ Case Modifications

### `(up)`

* Convert previous word to **UPPERCASE**

```
"go (up)"
→ "GO"
```

---

### `(low)`

* Convert previous word to **lowercase**

---

### `(cap)`

* Capitalize previous word (first letter uppercase)

---

### With a number: `(up, N)` / `(low, N)` / `(cap, N)`

Apply transformation to the **previous N words**.

Example:

```
"This is amazing (up, 2)"
→ "This is AMAZING"
```

Important:

* The modifier affects the words **before it**
* Then the modifier itself is removed

---

## 3️⃣ Punctuation Formatting

You must fix spacing for:

```
. , ! ? : ;
```

### Rules:

* No space before punctuation
* Exactly one space after punctuation

Example:

```
"Hello ,world !"
→ "Hello, world!"
```

---

### Special case: grouped punctuation

For:

* `...`
* `!?`

Keep them grouped and attach to the previous word:

```
"I was thinking ..."
→ "I was thinking..."
```

---

## 4️⃣ Single Quotes `'`

Rules:

* Quotes always come in pairs
* No spaces inside them

Example:

```
'I am awesome'
NOT
' awesome '
```

If multiple words inside:

```
' I am great '
→ 'I am great'
```

You must:

* Remove spaces immediately inside quotes
* Keep quotes attached to text inside

---

## 5️⃣ "a" → "an" Rule

If the word **"a"** is followed by:

* a vowel (a, e, i, o, u)
* or an `h`

It must become **"an"**

Example:

```
"a apple" → "an apple"
"a honest man" → "an honest man"
```

⚠ Important:

* Case insensitive (A → An if needed)
* Only when grammatically required

---

# 📂 Technical Requirements

## Must be written in:

* **Go**

## Allowed:

* Only **standard Go packages**

You’ll likely need:

* `os`
* `bufio`
* `strings`
* `strconv`
* `unicode`

---

# 🧪 Testing Expectations

Since auditors will evaluate you:

* Create your own test files
* Test edge cases:

  * Multiple modifiers in a row
  * Nested punctuation
  * Multiple quote pairs
  * `(up, 10)` when less than 10 words exist
  * Invalid formatting

It’s strongly recommended to:

* Separate logic into functions
* Possibly write unit tests (`_test.go` files)

---

# 🧠 What You’re Practicing

This project teaches:

### 1️⃣ File System API (Go)

* Reading files
* Writing files
* Handling arguments

### 2️⃣ String manipulation

* Splitting words
* Handling indexes
* Managing slices

### 3️⃣ Numeric conversion

* Hex → decimal
* Binary → decimal
* Using `strconv`

### 4️⃣ Text parsing logic

* Tokenizing text
* Detecting modifiers
* Carefully managing edge cases

---

# 🧩 Implementation Strategy (Recommended)

Here’s a logical order to build it:

1. ✅ Read input file
2. ✅ Tokenize text properly (don’t just split by spaces blindly — punctuation matters)
3. ✅ Process modifiers:

   * hex/bin
   * case transformations
4. ✅ Fix punctuation spacing
5. ✅ Fix quotes
6. ✅ Fix “a” → “an”
7. ✅ Write output file

---

# ⚠ Common Mistakes to Avoid

* Modifying text while iterating incorrectly (index shifting bugs)
* Not removing the modifier after applying it
* Breaking punctuation groups like `...`
* Ignoring edge cases in `(cap, N)`
* Not handling uppercase/lowercase "A"

---

# 📋 Final Deliverable

Your program must work like:

```
go run . input.txt output.txt
```

And produce the exact formatted output required.

