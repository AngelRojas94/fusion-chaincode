package main

import (
	"encoding/json"
	"testing"

	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
	"github.com/stretchr/testify/require"
)

// Este es un Mock (simulador) más completo que cumple con lo que el contrato espera.
type MockTransactionContext struct {
	contractapi.TransactionContext
	stub *shim.MockStub
}

func (ctx *MockTransactionContext) GetStub() contractapi.StubInterface {
	return ctx.stub
}

// Esta función prepara el entorno para cada prueba.
func setupTest(t *testing.T) (*SmartContract, *MockTransactionContext) {
	// 1. Crea una instancia de nuestro contrato inteligente.
	sc := new(SmartContract)
	
	// 2. Crea un "stub" de la blockchain, que es nuestra base de datos falsa en memoria.
	stub := shim.NewMockStub("TestStub", sc)

	// 3. Crea el contexto de transacción falso, uniendo el stub a él.
	ctx := new(MockTransactionContext)
	ctx.stub = stub

	return sc, ctx
}

func TestCreateWallet(t *testing.T) {
	// Arrange: Preparamos el entorno de prueba.
	chaincode, ctx := setupTest(t)

	// Act: Ejecutamos la función que queremos probar.
	err := chaincode.CreateWallet(ctx, "1234567-8", "Angel Rojas")
	
	// Assert: Verificamos que los resultados sean los correctos.
	require.NoError(t, err, "La creación de la billetera no debería dar error")

	// Verificamos directamente en la "falsa" base de datos que el dato se guardó.
	assetJSON, err := ctx.stub.GetState("1234567-8")
	require.NoError(t, err)
	require.NotNil(t, assetJSON, "La billetera debería existir después de crearla")

	// Verificamos que los datos guardados sean correctos.
	var asset Asset
	json.Unmarshal(assetJSON, &asset)
	require.Equal(t, "Angel Rojas", asset.OwnerName)
	require.Equal(t, 0, asset.Balance, "El saldo inicial debe ser 0")
}