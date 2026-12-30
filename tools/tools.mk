include ../../versions.mk

RTA          = ../rta@$(RTA_VERSION)$(EXE)
TRIDENT      = ../trident@$(TRIDENT_VERSION)$(EXE)
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) --include=go deadcode
GO           = $(RTA) go

.DEFAULT_GOAL := ps

# installs the tool binaries using the rules in the root Makefile
${RTA}:
	@$(MAKE) -C ../.. --no-print-directory bootstrap-rta

${TRIDENT}:
	@$(MAKE) -C ../.. --no-print-directory tools/$(notdir $(TRIDENT))
