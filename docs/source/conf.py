# Configuration file for the Sphinx documentation builder.
#
# For the full list of built-in configuration values, see the documentation:
# https://www.sphinx-doc.org/en/master/usage/configuration.html

# -- Project information -----------------------------------------------------
# https://www.sphinx-doc.org/en/master/usage/configuration.html#project-information

project = 'BlackDagger'
copyright = '2024–2026, BlackDagger Developers'
author = 'BlackDagger Developers'
release = '2.6.1-local'

# -- General configuration ---------------------------------------------------
# https://www.sphinx-doc.org/en/master/usage/configuration.html#general-configuration

extensions = []

templates_path = ['_templates']
exclude_patterns = ['_static/*.rst']


# -- Options for HTML output -------------------------------------------------
# https://www.sphinx-doc.org/en/master/usage/configuration.html#options-for-html-output


html_theme = 'sphinx_rtd_theme'
# Copy only the guide styles, table labels and the product logo. Historical
# interface captures in _static are not part of the current guide.
html_static_path = ['_static/css', '_static/js']
html_js_files = ['guide.js']
# Local file URLs cannot fetch result snippets across documents.
html_show_search_summary = False
html_css_files = ['custom.css']
html_logo = '_static/logo.png'
html_theme_options = {
    'style_external_links': True,
    'style_nav_header_background': '#333333',  # Header background
}

language = 'en'
html_title = f"BlackDagger {release}"
html_show_sourcelink = False
html_copy_source = False
