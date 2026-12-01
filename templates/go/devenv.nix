# Go year: days are packages of the root module (go.mod), sharing internal/aoc.
{ pkgs, ... }:

{
  languages.go.enable = true;

  packages = with pkgs; [
    golangci-lint
    delve
  ];

  git-hooks.hooks.gofmt.enable = true;
}
