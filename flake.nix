# ──────────────────────────────────────────────────────────
# flake.nix
# System: theronstein-site
# Build the public snapshot without access to the career workspace.
{
  description = "Theron Stein portfolio and resume";
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };
  outputs =
    { self, nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in
    {
      packages.${system}.default = pkgs.buildGoModule {
        pname = "theronstein-site";
        version = self.shortRev or self.dirtyShortRev or "dev";
        src = self;
        vendorHash = null;
        env.CGO_ENABLED = "0";
        ldflags = [
          "-s"
          "-w"
        ];
        meta.mainProgram = "theronstein-site";
      };
      formatter.${system} = pkgs.nixfmt;
      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          go
          gopls
          python3
          typst
        ];
      };
    };
}
