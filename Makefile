.PHONY: test run install

install:
	pip install -e .

test:
	PYTHONPATH=src python -m unittest discover -s checks -v

run:
	python -m delta_force_software_2026 --list
# 8mzw-b68e
# vn9wa6
