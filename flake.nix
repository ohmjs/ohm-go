{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";

    # The Markdown formatter and the prompt-history recorder: the
    # commands the git hooks and the agent's Stop hook run. `follows`
    # makes one nixpkgs build both flakes, so there is one Go toolchain
    # in the closure. `nix flake update repo-tools` bumps them.
    repo-tools.url = "github:wxio/repo-tools";
    repo-tools.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs =
    { nixpkgs, flake-utils, repo-tools, ... }:
    flake-utils.lib.eachSystem [ "aarch64-darwin" "x86_64-linux" ] (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        adl = pkgs.callPackage (
          {
            stdenv,
            fetchurl,
            unzip,
          }:
          let
            version = "1.2.3";
            src = fetchurl (
              if stdenv.isDarwin && stdenv.hostPlatform.isAarch64 then
                {
                  url = "https://github.com/adl-lang/adl/releases/download/v${version}/adl-bindist-${version}-macos-arm64.zip";
                  sha256 = "sha256-IAdm+tWqRwkoCWfMn69KIdG6rAztRU+aZDQTGGWfZJY=";
                }
              else if stdenv.isLinux && stdenv.hostPlatform.isx86_64 then
                {
                  url = "https://github.com/adl-lang/adl/releases/download/v${version}/adl-bindist-${version}-linux-x64.zip";
                  sha256 = "sha256-5V/RU8LV78NkcE3pu9fkMvbjb184QYO33MjqRtlQPJE=";
                }
              else
                throw "adl: unsupported platform ${stdenv.hostPlatform.system}, only macos-arm64 and linux-x64 are available"
            );
          in
          stdenv.mkDerivation {
            pname = "adl";
            inherit version src;

            nativeBuildInputs = [ unzip ];
            sourceRoot = ".";

            installPhase = ''
              mkdir -p $out/bin $out/lib
              cp bin/adlc $out/bin/
              cp -r lib/* $out/lib/
              chmod +x $out/bin/*
            '';

            meta = {
              description = "Helix ADL tool";
              platforms = [
                "aarch64-darwin"
                "x86_64-linux"
              ];
            };
          }
        ) { };
        # md-tmpl rewrites a Markdown block with the output of the
        # command in its tag. The plan-report hook runs it over
        # docs/features/README.md. It is not in nixpkgs, so it is built
        # from its tag. Bump `version` and both hashes together: set
        # each to `lib.fakeHash` in turn and read the right one off the
        # build.
        md-tmpl = pkgs.buildGoModule rec {
          pname = "md-tmpl";
          version = "1.3.0";

          src = pkgs.fetchFromGitHub {
            owner = "jpillora";
            repo = "md-tmpl";
            rev = "v${version}";
            hash = "sha256-kOM6lUpb1ed0jFeMChpYKwRsiqUnWqe4moBUn45XDiU=";
          };

          vendorHash = "sha256-W3dnH4BoIDOCJY4uIyHQslRt4YgsAgCnZPkEexajqhk=";

          meta = {
            description = "Markdown templating with shell commands";
            homepage = "https://github.com/jpillora/md-tmpl";
            mainProgram = "md-tmpl";
          };
        };
        devPackages = with pkgs; [
          adl
          go
          # The task runner, for Taskfile.yml: tags, go.mod bumps, tests.
          go-task
          # prek runs the git hooks of prek.toml. `prek install` writes
          # .git/hooks/pre-commit.
          prek
          # StageCraft runs each project command as
          # `direnv exec <worktree> <words>`. A machine that has direnv
          # outside the shell does not need this line.
          direnv
          # The Markdown block rewriter the plan-report hook runs.
          md-tmpl
          # md-table-fmt, plan-report, prompt-history-record and
          # prompt-history-guard, from wxio/repo-tools, pinned by
          # flake.lock.
          repo-tools.packages.${system}.default
        ];
      in
      {
        devShells = {
          default = pkgs.mkShell {
            buildInputs = devPackages;
          };
          ci = pkgs.mkShell {
            buildInputs = devPackages;
            SHELLOPTS = "errexit:pipefail";
          };
        };
      }
    );
}
