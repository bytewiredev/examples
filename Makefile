EXAMPLES = counter pages todo

.PHONY: build clean $(EXAMPLES)

# Build all examples
build: $(EXAMPLES)

$(EXAMPLES):
	$(MAKE) -C $@ build

# Run a specific example: make run-counter, make run-pages, make run-todo
run-%:
	$(MAKE) -C $* run

# Clean all examples
clean:
	@for dir in $(EXAMPLES); do $(MAKE) -C $$dir clean; done
