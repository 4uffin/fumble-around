{
  inputs.pkgsSrc.url = "nixpkgs/nixos-23.05";
  inputs.utils.url = "github:numtide/flake-utils";

  outputs = {

    self, pkgsSrc, utils

  }: utils.lib.eachSystem utils.lib.allSystems (system: let

    pkgs = import pkgsSrc { inherit system; };

  in {

    defaultPackage = pkgs.buildGoModule {
      pname = "fumble-around";
      version = "dev";
      src = ./.;

      vendorSha256 = "sha256-zW6cykU6z4PC/koHhN+rJtLquwfa+gm5UmKpvPXLxwY=";

      subPackages = [ "cmd/fumble-around" ];

      # disable tests
      checkPhase = '''';
    };

    devShell = pkgs.mkShell {
      buildInputs = [ pkgs.go pkgs.sqlite pkgs.amfora ];
      shellHook = ''
        export FUMBLE_AROUND_STORE_DIR="/tmp/fumble-around"
        mkdir -p "$FUMBLE_AROUND_STORE_DIR"

        echo "Loading test data...."
        go run ./cmd/load-test-data
      '';
    };

  });
}
