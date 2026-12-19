# Minimal makefile for Sphinx documentation
#

# You can set these variables from the command line, and also
# from the environment for the first two.
SPHINXOPTS    ?=
SPHINXBUILD   ?= sphinx-build
SOURCEDIR     = source
BUILDDIR      = build

# Put it first so that "make" without argument is like "make help".
help:
	@$(SPHINXBUILD) -M help "$(SOURCEDIR)" "$(BUILDDIR)" $(SPHINXOPTS) $(O)

.PHONY: help Makefile build check check-examples check-workspace local

# Catch-all target: route all unknown targets to Sphinx using the new
# "make mode" option.  $(O) is meant as a shortcut for $(SPHINXOPTS).
%: Makefile
	@$(SPHINXBUILD) -M $@ "$(SOURCEDIR)" "$(BUILDDIR)" $(SPHINXOPTS) $(O)

local:
	sphinx-autobuild --watch source --port 8000 --open-browser --delay 1 source build/html

install-dependencies:
	python -m pip install -r requirements.txt

install-libs:
	python -m pip install -r requirements.txt sphinx-autobuild

build:
	$(SPHINXBUILD) -E -W -b html -d $(BUILDDIR)/doctrees $(SOURCEDIR) $(BUILDDIR)/html

check: build
	python3 -B check_docs.py $(BUILDDIR)/html

check-examples: check
	python3 -B -m unittest -v test_examples

check-workspace: check
	python3 -B ../acceptance/library.py
	python3 -B check_workspace.py

PYTHON_VER = 3.12.7

venv:
	pyenv local $(PYTHON_VER)
	python -m venv .venv

install-python:
	@pyenv install $(PYTHON_VER)

gen-pot-files:
	sphinx-intl update -p build/gettext -l en
