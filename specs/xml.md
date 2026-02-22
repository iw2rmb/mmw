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

## Confluence 5.9 Macro Catalog (Merged)

Reference index: `https://confluence.atlassian.com/conf59/macros-792499066.html`

| Macro | Short spec | Source |
|---|---|---|
| Activity Stream Macro | The Activity Stream macro is a specific instance of the Gadget macro. | https://confluence.atlassian.com/conf59/activity-stream-macro-792499067.html |
| Anchor Macro | Allows you to link to a specific part of a page. | https://confluence.atlassian.com/conf59/anchor-macro-792499068.html |
| Attachments Macro | The Attachments macro displays a list of files attached to a page. | https://confluence.atlassian.com/conf59/attachments-macro-792499069.html |
| Blog Posts Macro | The Blog Posts macro allows you to display blog posts on a Confluence page. | https://confluence.atlassian.com/conf59/blog-posts-macro-792499071.html |
| Change-History Macro | The Change-History macro shows the history of updates made to a page: version number, author, date and comment. | https://confluence.atlassian.com/conf59/change-history-macro-792499072.html |
| Chart Macro | The Chart macro allows you to display a chart based on tabular data. | https://confluence.atlassian.com/conf59/chart-macro-792499074.html |
| Cheese Macro | The Cheese macro simply displays the words "I like cheese!" You can use this macro to test the Confluence macro functionality. | https://confluence.atlassian.com/conf59/cheese-macro-792499079.html |
| Children Display Macro | Use the Children Display macro to list the child pages of a page and the further descendants (children's children). | https://confluence.atlassian.com/conf59/children-display-macro-792499081.html |
| Code Block Macro | The Code Block macro allows you to display source code in your page with syntax highlighting, like the one below: | https://confluence.atlassian.com/conf59/code-block-macro-792499083.html |
| Column Macro | Used with the Section macro to define columns on a page. | https://confluence.atlassian.com/conf59/column-macro-792499085.html |
| Content by Label Macro | The Content by Label macro is used to display lists of pages, blog posts or attachments that have particular labels. | https://confluence.atlassian.com/conf59/content-by-label-macro-792499087.html |
| Content by User Macro | The Content by User macro generates a tabulated list of the content items, throughout the Confluence installation, that have been created by a specified Confluence user. | https://confluence.atlassian.com/conf59/content-by-user-macro-792499090.html |
| Content Report Table Macro | The Content Report Table macro displays a set of pages and blog posts in tabular format, based on the labels specified in the macro parameters. | https://confluence.atlassian.com/conf59/content-report-table-macro-792499092.html |
| Contributors Macro | The Contributors macro displays a list of Confluence users who have made a contribution of some type to a page. | https://confluence.atlassian.com/conf59/contributors-macro-792499093.html |
| Contributors Summary Macro | The Contributors Summary macro displays a table of contribution-based statistics for a set of pages. | https://confluence.atlassian.com/conf59/contributors-summary-macro-792499096.html |
| Create from Template Macro | The Create from Template macro displays a button on a page, linked to a specific template. | https://confluence.atlassian.com/conf59/create-from-template-macro-792499098.html |
| Create Space Button Macro | The Create Space Button macro displays a create space icon that links to the 'Create Space' page. | https://confluence.atlassian.com/conf59/create-space-button-macro-792499100.html |
| Excerpt Include Macro | The Excerpt Include macro is used to display 'excerpted' (that is, a segment of) content from one page in another. | https://confluence.atlassian.com/conf59/excerpt-include-macro-792499101.html |
| Excerpt Macro | The Excerpt macro is used to mark a part of a page's content for re-use. | https://confluence.atlassian.com/conf59/excerpt-macro-792499102.html |
| Expand Macro | The Expand macro displays an expandable/collapsible section of text on your page. | https://confluence.atlassian.com/conf59/expand-macro-792499106.html |
| Favourite Pages Macro | Use the Favourite Pages macro to display a list of your favourite pages on a Confluence page. | https://confluence.atlassian.com/conf59/favourite-pages-macro-792499107.html |
| Gadget Macro | Gadgets are small applications that can offer dynamic content. | https://confluence.atlassian.com/conf59/gadget-macro-792499109.html |
| Gallery Macro | The Gallery macro displays a collection of thumbnail images in a table, based on the images attached to a Confluence page. | https://confluence.atlassian.com/conf59/gallery-macro-792499110.html |
| Global Reports Macro | The Global Reports macro displays a list of links to some reports about content on your site. | https://confluence.atlassian.com/conf59/global-reports-macro-792499119.html |
| HTML Include Macro | The HTML Include macro allows you to include the contents of an external HTML file (a webpage) in a Confluence page. | https://confluence.atlassian.com/conf59/html-include-macro-792499122.html |
| HTML Macro | The HTML macro allows you to add HTML code to a Confluence page. | https://confluence.atlassian.com/conf59/html-macro-792499123.html |
| IM Presence Macro | The IM Presence macro indicates graphically when a contact is signed into an Instant Messaging (IM) service. | https://confluence.atlassian.com/conf59/im-presence-macro-792499124.html |
| Include Page Macro | You can use the Include Page macro to display the contents of one Confluence page or blog post in another page or blog post. | https://confluence.atlassian.com/conf59/include-page-macro-792499125.html |
| Info, Tip, Note, and Warning Macros | The Info, Tip, Note, and Warning macros allow you to highlight information on a Confluence page. | https://confluence.atlassian.com/conf59/info-tip-note-and-warning-macros-792499127.html |
| JIRA Chart Macro | If your Confluence site is connected to a JIRA application, you can display issues as charts on Confluence pages. | https://confluence.atlassian.com/conf59/jira-chart-macro-792499235.html |
| JIRA Issues Macro | If your Confluence site is connected to a JIRA application, you can create and display JIRA issues on Confluence pages. | https://confluence.atlassian.com/conf59/jira-issues-macro-792499129.html |
| JUnit Report Macro | The JUnit Report macro displays a summary of JUnit test results from a directory accessible by the Confluence server. | https://confluence.atlassian.com/conf59/junit-report-macro-792499136.html |
| Labels List Macro | The Labels List macro displays a list of all labels within the current space. | https://confluence.atlassian.com/conf59/labels-list-macro-792499137.html |
| Livesearch Macro | The Livesearch macro allows you to add a search box to a Confluence page. | https://confluence.atlassian.com/conf59/livesearch-macro-792499138.html |
| Loremipsum Macro | The Loremipsum macro displays paragraphs of pseudo-Latin text ( more information ). | https://confluence.atlassian.com/conf59/loremipsum-macro-792499139.html |
| Multimedia Macro | The multimedia macro is used to embed attached video, animation and other multimedia files on a Confluence page. | https://confluence.atlassian.com/conf59/multimedia-macro-792499140.html |
| Navigation Map Macro | The Navigation Map macro displays a navigable map of the pages tagged with a given label. | https://confluence.atlassian.com/conf59/navigation-map-macro-792499141.html |
| Network Macro | The Network macro displays a list of Network activity on a Confluence page or blog post. | https://confluence.atlassian.com/conf59/network-macro-792499142.html |
| Noformat Macro | The Noformat macro displays a block of text in monospace font with no other formatting. | https://confluence.atlassian.com/conf59/noformat-macro-792499146.html |
| Office Excel Macro | The Office Excel macro is going away in a future release | https://confluence.atlassian.com/conf59/office-excel-macro-792499147.html |
| Office PowerPoint Macro | The Office PowerPoint macro is going away in a future release | https://confluence.atlassian.com/conf59/office-powerpoint-macro-792499149.html |
| Office Word Macro | The Office Word macro is going away in a future release | https://confluence.atlassian.com/conf59/office-word-macro-792499150.html |
| Page Index Macro | The Page Index macro creates a hyperlinked alphabetical index of all page titles within the current space. | https://confluence.atlassian.com/conf59/page-index-macro-792499151.html |
| Page Properties Macro | The Page Properties and Page Properties Report macro work together to enable you to show summary information from one page on a another page. | https://confluence.atlassian.com/conf59/page-properties-macro-792499154.html |
| Page Properties Report Macro | The Page Properties and Page Properties Report macro work together to enable you to show summary information from one page on a another page. | https://confluence.atlassian.com/conf59/page-properties-report-macro-792499165.html |
| Page Tree Macro | The Page Tree macro displays a dynamic, hierarchical list of pages starting from a specified parent (root) page. | https://confluence.atlassian.com/conf59/page-tree-macro-792499177.html |
| Page Tree Search Macro | Using the Page Tree Search macro, you can add a search box to your Confluence page. | https://confluence.atlassian.com/conf59/page-tree-search-macro-792499178.html |
| Panel Macro | The Panel macro displays a block of text within a customisable panel, like this: | https://confluence.atlassian.com/conf59/panel-macro-792499179.html |
| PDF Macro | The PDF macro is going away in a future release | https://confluence.atlassian.com/conf59/pdf-macro-792499181.html |
| Popular Labels Macro | The Popular Labels macro displays the most popular labels used throughout your Confluence site or within a space. | https://confluence.atlassian.com/conf59/popular-labels-macro-792499182.html |
| Profile Picture Macro | You can use the Profile Picture macro to display a user's profile picture on a page, and it's useful for things like creating team pages that show all members of a project team. | https://confluence.atlassian.com/conf59/profile-picture-macro-792499183.html |
| Recently Updated Dashboard Macro | The Recently Updated Dashboard macro displays a list of the most recently changed pages, blogs and files in your site. | https://confluence.atlassian.com/conf59/recently-updated-dashboard-macro-792499186.html |
| Recently Updated Macro | The Recently Updated macro displays a list of the most recently changed content within Confluence. | https://confluence.atlassian.com/conf59/recently-updated-macro-792499187.html |
| Recently Used Labels Macro | The Recently Used Labels macro displays a list of the labels that have been most recently added to a page, blog post or attachment. | https://confluence.atlassian.com/conf59/recently-used-labels-macro-792499188.html |
| Related Labels Macro | The Related Labels macro lists all labels from every page which has one or more labels in common with the current page. | https://confluence.atlassian.com/conf59/related-labels-macro-792499189.html |
| Roadmap Planner Macro | Create simple, visual timelines that are useful for planning projects, software releases and much more with the Roadmap macro. | https://confluence.atlassian.com/conf59/roadmap-planner-macro-792499190.html |
| RSS Feed Macro | The RSS Feed macro embeds an RSS feed on a page. | https://confluence.atlassian.com/conf59/rss-feed-macro-792499194.html |
| Search Results Macro | The Search Results macro searches your Confluence site based on search terms specified in the macro parameters, and displays the results on the wiki page. | https://confluence.atlassian.com/conf59/search-results-macro-792499195.html |
| Section Macro | Used with the Column macro to define columns on a page. | https://confluence.atlassian.com/conf59/section-macro-792499196.html |
| Space Attachments Macro | The Space Attachments macro displays a list of all files attached to pages in a space. | https://confluence.atlassian.com/conf59/space-attachments-macro-792499198.html |
| Space Details Macro | The Space Details macro displays the details of a Confluence space, including the space name, description, and more. | https://confluence.atlassian.com/conf59/space-details-macro-792499200.html |
| Space Jump Macro | This page describes the Space Jump macro, which is provided with the Documentation theme . | https://confluence.atlassian.com/conf59/space-jump-macro-792499201.html |
| Spaces List Macro | Use the Spaces List macro to display a list of spaces on a page. | https://confluence.atlassian.com/conf59/spaces-list-macro-792499206.html |
| Status Macro | The Status macro displays a coloured lozenge (a rounded box) that is useful for reporting project status. | https://confluence.atlassian.com/conf59/status-macro-792499207.html |
| Table of Contents Macro | The Table of Contents macro scans the headings on the current Confluence page to create a table of contents based on those headings. | https://confluence.atlassian.com/conf59/table-of-contents-macro-792499210.html |
| Table of Content Zone Macro | You can use the Table of Content Zone macro to mark out a section (zone) within the page from which to create a table of contents. | https://confluence.atlassian.com/conf59/table-of-content-zone-macro-792499214.html |
| Task Report Macro | Use the Task Report macro to display a list of tasks on a page. | https://confluence.atlassian.com/conf59/task-report-macro-792499232.html |
| User List Macro | The User List macro displays a list of Confluence users, based on their group membership. | https://confluence.atlassian.com/conf59/user-list-macro-792499221.html |
| User Profile Macro | The User Profile macro displays a short summary of a given Confluence user's profile. | https://confluence.atlassian.com/conf59/user-profile-macro-792499223.html |
| View File Macro | The View File macros are going away in a future release | https://confluence.atlassian.com/conf59/view-file-macro-792499226.html |
| Widget Connector Macro | Embed online videos, slideshows, photostreams and more directly into your page with the Widget Connector macro. | https://confluence.atlassian.com/conf59/widget-connector-macro-792499227.html |
