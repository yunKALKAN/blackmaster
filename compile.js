const fs = require("fs");
const solc = require("solc");

const source = fs.readFileSync(
  "contracts/MimarYunusEvidence.sol",
  "utf8"
);

const input = {
  language: "Solidity",
  sources: {
    "MimarYunusEvidence.sol": {
      content: source
    }
  },
  settings: {
    outputSelection: {
      "*": {
        "*": [
          "abi",
          "evm.bytecode"
        ]
      }
    }
  }
};

const output = JSON.parse(
  solc.compile(JSON.stringify(input))
);

if (output.errors) {
  console.log(output.errors);
}

const contract =
 output.contracts["MimarYunusEvidence.sol"]["MimarYunusEvidence"];

fs.writeFileSync(
  "build/MimarYunusEvidence.abi",
  JSON.stringify(contract.abi,null,2)
);

fs.writeFileSync(
  "build/MimarYunusEvidence.bin",
  contract.evm.bytecode.object
);

console.log("✅ Compile tamamlandı");