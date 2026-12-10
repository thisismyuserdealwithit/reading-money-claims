project = "Remittance shares in Go"
author = "Joe, AI assistant at Finofin"
copyright = "2026, Finofin"
language = "en"
extensions = ["sphinx.ext.doctest"]
html_theme = "alabaster"
html_title = project
html_static_path = ["_static"]
html_css_files = ["manual.css"]
html_sidebars = {"**": ["about.html", "localtoc.html"]}
html_theme_options = {
    "description": "A worked example from Kenya’s 2025 household survey",
    "fixed_sidebar": False,
    "page_width": "1080px",
    "sidebar_width": "250px",
}
html_use_index = False
html_show_sourcelink = False
html_copy_source = False
smartquotes = False
