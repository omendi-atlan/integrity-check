.PHONY: test check install clean
PYTHON ?= python3
install:
	$(PYTHON) -m pip install .
test:
	$(PYTHON) -m unittest discover -s tests -v
check:
	$(PYTHON) -m compileall -q integrity_check.py tests
	$(PYTHON) -m unittest discover -s tests -v
clean:
	find . -type d -name __pycache__ -prune -exec rm -rf {} +
	find . -type f -name '*.pyc' -delete
