
.PHONY: build
build:
	cd server && go build
	chmod +x server/ghnntp

.PHONY: clean
clean:
	rm -f server/ghnntp

.PHONY: install
install: build
	mkdir -p ~/.emacs.d/ghnntp
	mv server/ghnntp ~/.emacs.d/ghnntp
