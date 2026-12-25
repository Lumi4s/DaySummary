{ pkgs ? import <nixpkgs> {} }:
pkgs.mkShell {
    packages = with pkgs; [
        go
        gopls
        golanci-lint
        delve
    ];
}