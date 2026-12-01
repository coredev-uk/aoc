# Shared tooling for every year. Languages come from the per-year modules
# imported in devenv.yaml (<year>/devenv.nix, copied from templates/<lang>).
{ pkgs, ... }:

{
  packages = with pkgs; [
    just
    watchexec
    coreutils # GNU date for today's day, also on macOS
    gnused
  ];

  enterShell = ''
    echo "aoc: just --list for recipes"
  '';

  # `devenv test`, which CI runs
  enterTest = "just check";
}
