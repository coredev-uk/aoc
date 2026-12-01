# Shared tooling for every year. Languages come from the per-year modules
# imported in devenv.yaml (<year>/devenv.nix, copied from templates/<lang>).
{ pkgs, ... }:

{
  packages = with pkgs; [
    just
    watchexec
    curl
    coreutils # GNU date for the unlock check, also on macOS
    gnused
  ];

  # .env (AOC_SESSION) is read by `just` (set dotenv-load), not exported to the shell
  dotenv.disableHint = true;

  enterShell = ''
    echo "aoc: just --list for recipes"
  '';
}
