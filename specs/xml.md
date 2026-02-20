# Confluence Storage Format XML Spec (Extracted)

## Source

- Reference: `https://confluence.atlassian.com/doc/confluence-storage-format-790796544.html`
- Page title: `Confluence Storage Format | Confluence Data Center 10.2 | Atlassian Documentation`
- Page id: `790796544`

## Section Index

- Storage Format Source Editor
- Headings
- Text effects
- Text breaks
- Lists
- Links
- Images
- Tables
- Page layouts
- Resource identifiers
- Template variables
- Instructional Text

## Namespaces and Element Families Observed

- `ac:*` Confluence storage elements and macros
- `ri:*` resource identifiers (pages, attachments, URLs, users, spaces, content entities)
- `at:*` template declaration/variable elements
- Standard XHTML/HTML elements: `p`, `h1..h6`, `strong`, `em`, `u`, `sub`, `sup`, `code`, `pre`, `blockquote`, `ul`, `ol`, `li`, `a`, `img`, `table`, `tr`, `th`, `td`, `hr`, `br`

## Extracted XML/XHTML Patterns

### Headings

```xml
<h1>Heading 1</h1>
<h2>Heading 2</h2>
<h3>Heading 3</h3>
```

`h4` to `h6` are also listed as following the same pattern.

### Text Effects

```xml
<strong>strong text</strong>
<em>Italics Text</em>
<span style="text-decoration: line-through;">strikethrough</span>
<u>underline</u>
<sup>superscript</sup>
<sub>subscript</sub>
<code>monospaced</code>
<pre>preformatted text</pre>
<blockquote><p>block quote</p></blockquote>
<span style="color: rgb(255,0,0);">red text</span>
<small>small text</small>
<big>big text</big>
<p style="text-align: center;">centered text</p>
<p style="text-align: right;">right aligned text</p>
```

### Text Breaks

```xml
<p>Paragraph 1</p>
<p>Paragraph 2</p>

Line 1 <br /> Line 2
<hr />
&mdash;
&ndash;
```

### Lists

```xml
<ul>
  <li>round bullet list item</li>
</ul>

<ol>
  <li>numbered list item</li>
</ol>

<ac:task-list>
  <ac:task>
    <ac:task-status>incomplete</ac:task-status>
    <ac:task-body>task list item</ac:task-body>
  </ac:task>
</ac:task-list>
```

### Links

```xml
<ac:link>
  <ri:page ri:content-title="Page Title" />
  <ac:plain-text-link-body><![CDATA[Link to another Confluence Page]]></ac:plain-text-link-body>
</ac:link>

<ac:link>
  <ri:attachment ri:filename="atlassian_logo.gif" />
  <ac:plain-text-link-body><![CDATA[Link to a Confluence Attachment]]></ac:plain-text-link-body>
</ac:link>

<a href="http://www.atlassian.com">Atlassian</a>

<ac:link ac:anchor="anchor">
  <ac:plain-text-link-body><![CDATA[Anchor Link]]></ac:plain-text-link-body>
</ac:link>

<ac:link ac:anchor="anchor">
  <ri:page ri:content-title="pagetitle"/>
  <ac:plain-text-link-body><![CDATA[Anchor Link]]></ac:plain-text-link-body>
</ac:link>
```

Embedded image in link body:

```xml
<ac:link ac:anchor="Anchor Link">
  <ac:link-body>
    <ac:image><ri:url ri:value="http://confluence.atlassian.com/images/logo/confluence_48_trans.png" /></ac:image>
  </ac:link-body>
</ac:link>
```

Rich and plain link-body variants:

```xml
<ac:link>
  <ri:page ri:content-title="Home" ri:space-key="SANDBOX" />
  <ac:link-body>Some <strong>Rich</strong> Text</ac:link-body>
</ac:link>

<ac:link>
  <ri:page ri:content-title="Plugin developer tutorial stuff" ri:space-key="TECHWRITING" />
  <ac:plain-text-link-body><![CDATA[A plain <text> link body]]></ac:plain-text-link-body>
</ac:link>
```

Permitted tags explicitly stated for `<ac:link-body>`:

- `b`
- `strong`
- `em`
- `i`
- `code`
- `tt`
- `sub`
- `sup`
- `br`
- `span`

### Images

```xml
<ac:image>
  <ri:attachment ri:filename="atlassian_logo.gif" />
</ac:image>

<ac:image>
  <ri:url ri:value="http://confluence.atlassian.com/images/logo/confluence_48_trans.png" />
</ac:image>
```

Image attributes listed in source:

- `ac:align`
- `ac:border`
- `ac:class`
- `ac:title`
- `ac:style`
- `ac:thumbnail`
- `ac:alt`
- `ac:height`
- `ac:width`
- `ac:vspace`
- `ac:hspace`

### Tables

```xml
<table>
  <tbody>
    <tr>
      <th>Table Heading Cell 1</th>
      <th>Table Heading Cell 2</th>
    </tr>
    <tr>
      <td>Normal Cell 1</td>
      <td>Normal Cell 2</td>
    </tr>
  </tbody>
</table>
```

Merged cells:

```xml
<table>
  <tbody>
    <tr>
      <th>Table Heading Cell 1</th>
      <th>Table Heading Cell 2</th>
    </tr>
    <tr>
      <td rowspan="2">Merged Cell</td>
      <td>Normal Cell 1</td>
    </tr>
    <tr>
      <td colspan="1">Normal Cell 2</td>
    </tr>
  </tbody>
</table>
```

### Page Layouts

Layout element set:

- `<ac:layout>` top-level layout container
- `<ac:layout-section ac:type="...">` row
- `<ac:layout-cell>` column/cell

Recognized `ac:type` values:

- `single` (1 cell)
- `two_equal` (2 equal cells)
- `two_left_sidebar` (narrow + wide)
- `two_right_sidebar` (wide + narrow)
- `three_equal` (3 equal cells)
- `three_with_sidebars` (narrow + wide + narrow)

Example:

```xml
<ac:layout>
  <ac:layout-section ac:type="single">
    <ac:layout-cell>{content}</ac:layout-cell>
  </ac:layout-section>
  <ac:layout-section ac:type="three_with_sidebars">
    <ac:layout-cell>{content}</ac:layout-cell>
    <ac:layout-cell>{content}</ac:layout-cell>
    <ac:layout-cell>{content}</ac:layout-cell>
  </ac:layout-section>
  <ac:layout-section ac:type="single">
    <ac:layout-cell>{content}</ac:layout-cell>
  </ac:layout-section>
</ac:layout>
```

### Emojis / Emoticons

```xml
<ac:emoticon ac:name="smile" />
<ac:emoticon ac:name="sad" />
<ac:emoticon ac:name="cheeky" />
<ac:emoticon ac:name="laugh" />
<ac:emoticon ac:name="wink" />
<ac:emoticon ac:name="thumbs-up" />
<ac:emoticon ac:name="thumbs-down" />
<ac:emoticon ac:name="information" />
<ac:emoticon ac:name="tick" />
<ac:emoticon ac:name="cross" />
<ac:emoticon ac:name="warning" />
```

### Resource Identifiers (`ri:*`)

```xml
<ri:page ri:space-key="FOO" ri:content-title="Test Page"/>
<ri:blog-post ri:space-key="FOO" ri:content-title="First Post" ri:posting-day="2012/01/30" />

<ri:attachment ri:filename>
  ... resource identifier for the container of the attachment ...
</ri:attachment>

<ri:attachment ri:filename="happy.gif" />
<ri:attachment ri:filename="happy.gif">
  <ri:page ri:space-key="TST" ri:content-title="Test Page"/>
</ri:attachment>

<ri:url ri:value="http://example.org/sample.gif"/>
<ri:shortcut ri:key="jira" ri:parameter="ABC-123">
<ri:user ri:userkey="2c9680f7405147ee0140514c26120003"/>
<ri:space ri:space-key="TST"/>
<ri:content-entity ri:content-id="123"/>
```

Note: the `ri:shortcut` snippet above is copied as presented in the reference docs (opening tag example).

### Template Variables (`at:*`)

```xml
<at:declarations>
  <at:string at:name="MyText" />
  <at:textarea at:columns="100" at:name="MyMulti" at:rows="5" />
  <at:list at:name="MyList">
    <at:option at:value="Apples" />
    <at:option at:value="Pears" />
    <at:option at:value="Peaches" />
  </at:list>
</at:declarations>

<p>A single-line text variable:&nbsp;<at:var at:name="MyText" /></p>
<p>A multi-line text variable:&nbsp;<at:var at:name="MyMulti" /></p>
<p>A selection list:&nbsp;<at:var at:name="MyList" /></p>
```

### Instructional Text / Placeholders

```xml
<ac:placeholder>
  This is an example of instruction text that will get replaced when a user selects the text and begins typing.
</ac:placeholder>

<ac:task-list>
  <ac:task>
    <ac:task-status>incomplete</ac:task-status>
    <ac:task-body>
      <ac:placeholder ac:type="mention">
        @mention example. This placeholder will automatically search for a user to mention in the page when the user begins typing.
      </ac:placeholder>
    </ac:task-body>
  </ac:task>
</ac:task-list>
```

## Extraction Notes

- This file is derived from the reference documentation examples, not from runtime API responses.
- The reference includes both explanatory prose and examples; snippets above are normalized from example code blocks.
- For converter implementation, treat this as practical syntax coverage rather than an XSD-level formal grammar.
