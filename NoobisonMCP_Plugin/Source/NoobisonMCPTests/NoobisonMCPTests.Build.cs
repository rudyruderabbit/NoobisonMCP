// Copyright (c) noobison-mcp project contributors. Apache-2.0 license.

using UnrealBuildTool;

public class NoobisonMCPTests : ModuleRules
{
	public NoobisonMCPTests(ReadOnlyTargetRules Target) : base(Target)
	{
		PCHUsage = PCHUsageMode.UseExplicitOrSharedPCHs;

		PublicDependencyModuleNames.AddRange(new string[]
		{
			"Core",
			"CoreUObject",
			"Engine",
		});

		PrivateDependencyModuleNames.AddRange(new string[]
		{
			"Json",
			"JsonUtilities",
			"HTTPServer",
			"NoobisonMCP",
		});
	}
}
