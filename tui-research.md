```parchment-meta
{
  "parchment_format": "parchment-single-file-v2",
  "kind": "note",
  "format_version": 2,
  "created_at": "2026-12-16T15:19:45.978791677Z",
  "modified_at": "2026-12-25T01:37:58.303267767Z"
}
```

<!-- parchment-body -->
# TUI Usability Study

I want to develop a style guide for Parchment based on researching examples of good TUI customer experiences.

This document has a list of TUIs I've researched and I have created a directory (`ui-examples`) of notable good TUIs. The format of file names in `ui-examples` is <application name>-<brief-description>.<file format>. I will include more notes below on what I found good useful about those examples.
Discuss and plan regarding terminals of different capabilities. My research is showing some TUI applications in modern terminals like Kitty having excellent visual appeal and understandability. Parchment ought to target these more capable terminals as its primary audience, but have reasonable fallback for less capable terminals.

## TUI/CLI Apps to Try

[x] [Helix](https://github.com/helix-editor/helix) - I looked at helix and had such a visceral negative reaction that I want to scale back the modal aspects of parchment where that makes sense. Takeaway => Parchment will not be vi-like. Quite the opposite. Parchment will aim for a low barrier to entry and understanding how to use it. The extreme modal behavior of applications like helix and vi will be considered an anti-pattern for Parchment.
[x] [Bubbletea examples](https://github.com/charmbracelet/bubbletea/tree/main/examples)
   * Bubbletea form: Good use of different colors and a light gray text for the input mask. It is missing input borders. This makes sense for CLI inputs, but it not sufficient in the TUI of parchment where we allow mouse clicking for selecting form inputs. The input borders make a clear mouse target. More generally, When something like a particular input or button is a target, it should have a visually apparent extent; the extent of a clickable thing could be shown by a border or by the whole thing having background shading or both or those. The sort of exception to this is editors for large amounts text; there is no good way to put borders around anything other than the whole area of the screen that the editor occupys.
  * Bubbletea loading spinner: I don't think I have seen a spinner in Parchment. We should have one since the application has a variety of non-instant functionality like loading large files, printing to a pdf. et cetera.
  * Glamour - is this what we use for previews? The two separte previews for documents thing needs to go away. Maybe load to the editor + nav.
  * Help - cli only or could it be used with little in TUI dialog like things such as export?
  * List - We don't use lists in stances like selecting the type of graph for a chart. We should.
  * Pager - How are we paging? Are we using this or doing something custom?
  * Pipe - We should support piped input where it makes sense such as created a note, document, or presentation from markdown. Likely should support creating a spreadsheet from piped csv or perhaps json. These features will fit well with making sure that parchment has a usable interface for AIs including an MCP.
  * Realtime - not sure it applies, but progressively loading large files might benefit from this feature.
  * Spinner - we could definitely use spinners for large file loading, export, and anything similar
  * Split editors - shows important concepts around focus where the focused input area receives a more prominent brighter border and the other input area gets a more gray or less bright border or no border depending on what makes sense.
  * Tabs - we're not using tabs for things like the different sheets within a single parchment spreadsheet. We probably should be. I also wonder if edit and preview should simply be tabs; lets investigate this instead of preview as a button/key where it currently is.
[x] [huh examples](https://github.com/charmbracelet/huh)
  * inputs - Good example of inputs with colors.
[x] [circumflex](https://github.com/bensadeh/circumflex) - clx
  * article list - Excellent if basic TUI for listing articles. Shows good use of primary and secondary text (white versus gray). Already read articles are gray and italics.
  * article view - Again basic but well executed. The most important thing, the article link is circled at the top with authors name in red. Overall, circumflex is a well executed "less is more" example. I think parchment will trend more toward Matcha's style because Parchment has so many features, but circumflex is good to see for comparison. Parchment notes are the one item more likely to be similar to circumflex.
[x] [gh-dash](https://www.github.com/dlvhdr/gh-dash) - gh dash - https://www.gh-dash.dev/getting-started/usage/
  * help - Shows a help icon in the lower left which opens a large list of commands. Better this than trying to put a button for everything in certain edit TUIs. Also good place to put less commonly used commands like how to get to help. We should see if it is possible for the items in help to be clickable buttons.
[x] [superfile](https://github.com/yorukot/superfile) - spf - https://superfile.dev/getting-started/tutorial/
  * UI - Good overall TUI with logical groupings and nice preview functionality. Not quite as good as Matcha but worth having an example.
[x] [log](https://github.com/charmbracelet/log) - library. How is parchment logging? Is there a reason we don't or shouldn't use this library?
[x] [pop](https://github.com/charmbracelet/pop) - Notable for its AI skill integration. Parchment needs a similar feature => https://github.com/charmbracelet/pop#ai-agents-and-skills
  * help - Similar to Freeze with good colors.
[x] [invoice](https://github.com/maaslalani/invoice) - Insufficient TUI but likely functionality to have by having a file templates feature in the future.
[x] [freeze](https://github.com/charmbracelet/freeze)
  * help - Freeze has superb cli help with good use of colors and aligned text.
[x] [calendar](https://github.com/maaslalani/calendar)
  * Demo - An excellent TUI with good use of color and different text weight and brightness similar to Matcha.
[x] [pom](https://github.com/maaslalani/pom)
  * Running - A small and basic app but with good use of colors and space.
[x] [micro](https://github.com/zyedidia/micro)
  * UI - Good UI in general. Parchment has many of color scheme features that Micro has. Micro does have a slightly background color difference for the current line selected.
[x] [lazygit](https://github.com/jesseduffield/lazygit)
  * UI - A fantastic Git TUI. Thematically probably the closest what Parchment hopes to look like. Ideally Parchment would be some combination of the complexity of Matcha and roughly look of lazygit.
[x] [Yazi](https://github.com/sxyazi/yazi) 
  * Inline Edit - One of the nicer things I liked in Yazi's UI was the inline edit rather than a dialog or something breaking flow by apearing in front of everything on the screen. This inline edit makes sense when there's only going to be one input. More inputs will need a dialog or spliting out a new pane on the right like we do with charts.
[x] [matcha](https://github.com/floatpane/matcha)
  * Compose Email - This interface shows good examples of text and icons in the border of TUI components used to convey the activity going on. Shows an "Attach" button with a "+" used as an icon; good example of how to make a button look like a button instead of just some text with a background. The input focus is currently on the "To" field. The field label is brighter and a solid bar is present to the left to help the user see what is currently focused. The bright bar to the left of the focus could be a feature useful in many of Parchment's large text inputs where it is easy to lose sight of the cursor in a sea of text.
  * Drafts - Good example of highlighting a particular item in a list. Again the text in the border is useful showing the name/title of the activity in the upper left and a count or paginator in the lower right. Note how more meta information like the paginator is grayer and or less bold text that the name/title in the upper left. Also note the input hints at the bottom of the page; the input itself is brighter/bolder and the description grayer and normal weight.
  * Settings - A basically ideal example of a settings page with good practices in general. Note how the left nav and main area have different border colors. That's because focus is on the left nav so it gets the brighter border. Nice looking on/off toggles; has both the visual and text of the setting value. Alignment is good as well for the settings and values; good use of a two column layout.
  * Theme - Excellent example of theme settings. Parchment should aim for something similar in a future feature to have theme settings.
  * Demo - shows many of the above features in a gif. Matcha has an interesting approach to AI and automation which is worth looking at => https://docs.matcha.email/Features/AI_AGENTS
[x] [postbear](https://github.com/carban/postbear)
  * UI - Good basic UI. Shows different border around the portion of the UI in focus as well as different brightness of the request selected (GET).
  * Input - Shows inputs in use with field masks giving way to actual user input. Loading spinner on an async action.
[x] [kanban](https://github.com/kanban-rs/kanban)
  * Demo - Generally good TUI with many choices similar to Matcha although Matcha is a little more slick and generally better in its look. Kanban doesn't do all the different brightness/bold text differences that Matcha does. Kanban is a little worse for it but still worth seeing for what it does right.
[x] [radiogogo](https://github.com/matteo-pacini/RadioGoGo)
  * Opening - a good initial UI overall. Good inputs usage and showing the options selected in the radio button list with a different color dot in the parenthesis. I don't like the way everything at the bottom flows together.
  * Station Selection - Clean, but more basic than I'd like. Makes the mistake of the top and bottom elements having the same background color as the row selection. That means the row selection doesn't as obviously identify itself. I included this as an example of more what not to do with colors. Good clean layout though. Good use of negative space and room around components.
[x] [presenterm](https://github.com/mfontanini/presenterm)
  * Slide Demo - Very impressive. Sets the bar for what Parchment's slideshow capabilities should be. This application really showcases What we should aim for in more advanced terminals like kitty: different text sizes, background color areas, impressive layout and alignment capabilities, inline interactive elements between code and execution. That inline interactive thing would be a better version of how we do spreadsheets in presentations and documents. Features not currently in Parchment will be added in the roadmap for 2.0. UI aspects for features Parchment already has should be in Parchment 1.0. Raw file for the demo is here => https://raw.githubusercontent.com/mfontanini/presenterm/refs/heads/master/examples/demo.md
[x] dblab
  * tree heirarchy - Left nav has a great tree view display. Good TUI overall as well.
[x] dolphin
  * form - dolphin has some of the best looking TUI dialogs for input that I saw. Nice borders and boundaries, icons to indicate an input is a dropdown list, different color buttons. The only thing I'd change is putting some whitespace between the buttons.
  * toast and icon buttons - dolphin shows good use of icons on buttons. Also using toast to let the user know when some async action finished. Classy! Much better than something like locking up the TUI until an async action completes.

## Improving UI elements:

Look into how [Glyphs](https://github.com/maaslalani/glyphs) might be used.

## Improving AI usability

I've several TUI/CLI applications include an MCP and pipes support so an AI can use them effectively. This would be an excellent add for Parchment as well. Having document suite usable by both humans and AI would be good usability improvement.

## Exploring better transitions

* [Harmonica](https://github.com/charmbracelet/harmonica)
* https://www.ryanjuckett.com/damped-springs/
