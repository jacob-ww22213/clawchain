// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IAgentReputation {
    function getReputation(address agent) external view returns (uint64);

    function getReputations(address[] memory agents)
        external
        view
        returns (uint64[] memory);

    function meetsReputation(address agent, uint64 minReputation)
        external
        view
        returns (bool);
}
