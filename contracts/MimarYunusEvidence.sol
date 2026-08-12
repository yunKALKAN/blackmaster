// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract MimarYunusEvidence {

    bytes32 private immutable i_evidenceHash;

    constructor(bytes32 _evidenceHash) {
        i_evidenceHash = _evidenceHash;
    }

    function getEvidenceHash()
        external
        view
        returns (bytes32)
    {
        return i_evidenceHash;
    }
}