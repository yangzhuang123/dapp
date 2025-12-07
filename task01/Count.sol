// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.10;

contract Count {

    event ItemSet(uint32 addCount, uint32 totalCount);

    uint32 public  count;

    function add(uint32 addCount) external {
        count = count + addCount;
        emit ItemSet(addCount, count);
    }

}
