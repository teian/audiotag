{ pkgs ? import <nixpkgs> {}, version ? "1.1.0" }:
pkgs.callPackage ./packaging/nix/default.nix { inherit version; }
