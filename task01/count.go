// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package main

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// Task01MetaData contains all meta data concerning the Task01 contract.
var Task01MetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"addCount\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"totalCount\",\"type\":\"uint32\"}],\"name\":\"ItemSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"addCount\",\"type\":\"uint32\"}],\"name\":\"add\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"count\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b5061025d8061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c806306661abd14610038578063cbe3a07214610056575b5f5ffd5b610040610072565b60405161004d919061012a565b60405180910390f35b610070600480360381019061006b9190610171565b610086565b005b5f5f9054906101000a900463ffffffff1681565b805f5f9054906101000a900463ffffffff166100a291906101c9565b5f5f6101000a81548163ffffffff021916908363ffffffff1602179055507f1e106c503391792bb78ab882a8b2acbe9b97efa361fc5b6f67014bebe649975b815f5f9054906101000a900463ffffffff16604051610101929190610200565b60405180910390a150565b5f63ffffffff82169050919050565b6101248161010c565b82525050565b5f60208201905061013d5f83018461011b565b92915050565b5f5ffd5b6101508161010c565b811461015a575f5ffd5b50565b5f8135905061016b81610147565b92915050565b5f6020828403121561018657610185610143565b5b5f6101938482850161015d565b91505092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f6101d38261010c565b91506101de8361010c565b9250828201905063ffffffff8111156101fa576101f961019c565b5b92915050565b5f6040820190506102135f83018561011b565b610220602083018461011b565b939250505056fea264697066735822122041e097b46abddb78e609ec9fc89f2e895dce682e58da0cc956ee36fee1527b8c64736f6c634300081f0033",
}

// Task01ABI is the input ABI used to generate the binding from.
// Deprecated: Use Task01MetaData.ABI instead.
var Task01ABI = Task01MetaData.ABI

// Task01Bin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use Task01MetaData.Bin instead.
var Task01Bin = Task01MetaData.Bin

// DeployTask01 deploys a new Ethereum contract, binding an instance of Task01 to it.
func DeployTask01(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Task01, error) {
	parsed, err := Task01MetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(Task01Bin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Task01{Task01Caller: Task01Caller{contract: contract}, Task01Transactor: Task01Transactor{contract: contract}, Task01Filterer: Task01Filterer{contract: contract}}, nil
}

// Task01 is an auto generated Go binding around an Ethereum contract.
type Task01 struct {
	Task01Caller     // Read-only binding to the contract
	Task01Transactor // Write-only binding to the contract
	Task01Filterer   // Log filterer for contract events
}

// Task01Caller is an auto generated read-only Go binding around an Ethereum contract.
type Task01Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Task01Transactor is an auto generated write-only Go binding around an Ethereum contract.
type Task01Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Task01Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type Task01Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// Task01Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type Task01Session struct {
	Contract     *Task01           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Task01CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type Task01CallerSession struct {
	Contract *Task01Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// Task01TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type Task01TransactorSession struct {
	Contract     *Task01Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// Task01Raw is an auto generated low-level Go binding around an Ethereum contract.
type Task01Raw struct {
	Contract *Task01 // Generic contract binding to access the raw methods on
}

// Task01CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type Task01CallerRaw struct {
	Contract *Task01Caller // Generic read-only contract binding to access the raw methods on
}

// Task01TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type Task01TransactorRaw struct {
	Contract *Task01Transactor // Generic write-only contract binding to access the raw methods on
}

// NewTask01 creates a new instance of Task01, bound to a specific deployed contract.
func NewTask01(address common.Address, backend bind.ContractBackend) (*Task01, error) {
	contract, err := bindTask01(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Task01{Task01Caller: Task01Caller{contract: contract}, Task01Transactor: Task01Transactor{contract: contract}, Task01Filterer: Task01Filterer{contract: contract}}, nil
}

// NewTask01Caller creates a new read-only instance of Task01, bound to a specific deployed contract.
func NewTask01Caller(address common.Address, caller bind.ContractCaller) (*Task01Caller, error) {
	contract, err := bindTask01(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &Task01Caller{contract: contract}, nil
}

// NewTask01Transactor creates a new write-only instance of Task01, bound to a specific deployed contract.
func NewTask01Transactor(address common.Address, transactor bind.ContractTransactor) (*Task01Transactor, error) {
	contract, err := bindTask01(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &Task01Transactor{contract: contract}, nil
}

// NewTask01Filterer creates a new log filterer instance of Task01, bound to a specific deployed contract.
func NewTask01Filterer(address common.Address, filterer bind.ContractFilterer) (*Task01Filterer, error) {
	contract, err := bindTask01(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &Task01Filterer{contract: contract}, nil
}

// bindTask01 binds a generic wrapper to an already deployed contract.
func bindTask01(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := Task01MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Task01 *Task01Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Task01.Contract.Task01Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Task01 *Task01Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Task01.Contract.Task01Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Task01 *Task01Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Task01.Contract.Task01Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Task01 *Task01CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Task01.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Task01 *Task01TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Task01.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Task01 *Task01TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Task01.Contract.contract.Transact(opts, method, params...)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint32)
func (_Task01 *Task01Caller) Count(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _Task01.contract.Call(opts, &out, "count")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint32)
func (_Task01 *Task01Session) Count() (uint32, error) {
	return _Task01.Contract.Count(&_Task01.CallOpts)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint32)
func (_Task01 *Task01CallerSession) Count() (uint32, error) {
	return _Task01.Contract.Count(&_Task01.CallOpts)
}

// Add is a paid mutator transaction binding the contract method 0xcbe3a072.
//
// Solidity: function add(uint32 addCount) returns()
func (_Task01 *Task01Transactor) Add(opts *bind.TransactOpts, addCount uint32) (*types.Transaction, error) {
	return _Task01.contract.Transact(opts, "add", addCount)
}

// Add is a paid mutator transaction binding the contract method 0xcbe3a072.
//
// Solidity: function add(uint32 addCount) returns()
func (_Task01 *Task01Session) Add(addCount uint32) (*types.Transaction, error) {
	return _Task01.Contract.Add(&_Task01.TransactOpts, addCount)
}

// Add is a paid mutator transaction binding the contract method 0xcbe3a072.
//
// Solidity: function add(uint32 addCount) returns()
func (_Task01 *Task01TransactorSession) Add(addCount uint32) (*types.Transaction, error) {
	return _Task01.Contract.Add(&_Task01.TransactOpts, addCount)
}

// Task01ItemSetIterator is returned from FilterItemSet and is used to iterate over the raw logs and unpacked data for ItemSet events raised by the Task01 contract.
type Task01ItemSetIterator struct {
	Event *Task01ItemSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *Task01ItemSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(Task01ItemSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(Task01ItemSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *Task01ItemSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *Task01ItemSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// Task01ItemSet represents a ItemSet event raised by the Task01 contract.
type Task01ItemSet struct {
	AddCount   uint32
	TotalCount uint32
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterItemSet is a free log retrieval operation binding the contract event 0x1e106c503391792bb78ab882a8b2acbe9b97efa361fc5b6f67014bebe649975b.
//
// Solidity: event ItemSet(uint32 addCount, uint32 totalCount)
func (_Task01 *Task01Filterer) FilterItemSet(opts *bind.FilterOpts) (*Task01ItemSetIterator, error) {

	logs, sub, err := _Task01.contract.FilterLogs(opts, "ItemSet")
	if err != nil {
		return nil, err
	}
	return &Task01ItemSetIterator{contract: _Task01.contract, event: "ItemSet", logs: logs, sub: sub}, nil
}

// WatchItemSet is a free log subscription operation binding the contract event 0x1e106c503391792bb78ab882a8b2acbe9b97efa361fc5b6f67014bebe649975b.
//
// Solidity: event ItemSet(uint32 addCount, uint32 totalCount)
func (_Task01 *Task01Filterer) WatchItemSet(opts *bind.WatchOpts, sink chan<- *Task01ItemSet) (event.Subscription, error) {

	logs, sub, err := _Task01.contract.WatchLogs(opts, "ItemSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(Task01ItemSet)
				if err := _Task01.contract.UnpackLog(event, "ItemSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseItemSet is a log parse operation binding the contract event 0x1e106c503391792bb78ab882a8b2acbe9b97efa361fc5b6f67014bebe649975b.
//
// Solidity: event ItemSet(uint32 addCount, uint32 totalCount)
func (_Task01 *Task01Filterer) ParseItemSet(log types.Log) (*Task01ItemSet, error) {
	event := new(Task01ItemSet)
	if err := _Task01.contract.UnpackLog(event, "ItemSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
