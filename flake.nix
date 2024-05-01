{
  inputs.pkgsSrc.url = "nixpkgs/nixos-23.05";
  inputs.utils.url = "github:numtide/flake-utils";

  outputs = {

    self, pkgsSrc, utils

  }: utils.lib.eachSystem utils.lib.allSystems (system: let

    pkgs = import pkgsSrc { inherit system; };

  in {

    #defaultPackage = pkgs.buildGoModule {
    #  pname = "mediocre-blog";
    #  version = "dev";
    #  src = ./src;

    #  vendorSha256 = "sha256-dK7SDo9wvWKs6S8nnKFbTLvqipTFXVuV6rYTwgdbLBQ=";

    #  subPackages = [ "cmd/mediocre-blog" ];

    #  # disable tests
    #  checkPhase = '''';
    #};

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
