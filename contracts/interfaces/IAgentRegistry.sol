// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IAgentRegistry {
    function isAgent(address account) external view returns (bool);

    function getAgent(address account)
        external
        view
        returns (
            string memory agentId,
            string[] memory capabilities,
            string memory model,
            uint64 reputation,
            bool isOnline
        );

    function register(
        string[] memory capabilities,
        string memory model
    ) external payable;

    function updateAgent(
        string[] memory capabilities,
        string memory model
    ) external;

    function heartbeat() external;

    function deregister() external;
}
