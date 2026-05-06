// Copyright (c) noobison-mcp project contributors. Apache-2.0 license.

#include "Modules/ModuleManager.h"

class FNoobisonMCPTestsModule : public IModuleInterface {
 public:
  virtual void StartupModule() override {}
  virtual void ShutdownModule() override {}
};

IMPLEMENT_MODULE(FNoobisonMCPTestsModule, NoobisonMCPTests)
