package main

import (
	"log"
	"github.com/gofiber/fiber/v2"
	"crypto/sha256"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"context"
	"math/big"
	"os"
	"strings"
	
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/joho/godotenv"
)

func main() {
	app := fiber.New()

	_= godotenv.Load()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
		"status": "ok",
		})
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	// Endpoint to hash a given string using SHA-256
	app.Post("/hash", func(c *fiber.Ctx) error {
		type Request struct {
			Name string `json:"name"`
		}
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		hash := sha256.Sum256([]byte(req.Name))
		hashString := hex.EncodeToString(hash[:])

		return c.JSON(fiber.Map{
			"hash": hashString,
		})
	})

	// send data to RON metamask service
	app.Post("/ron-send", func(c *fiber.Ctx) error {
		type Request struct {
			Data string `json:"data"`
		}

		// connect to RON
		client, err := ethclient.Dial("https://saigon-testnet.roninchain.com/rpc")
		if err != nil {
			log.Fatal(err)
		}


		privateKey, err := crypto.HexToECDSA(os.Getenv("PRIVATE_KEY"))

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Invalid private key",
			})
		}

		publicKey := privateKey.Public()
		publicKeyECDSA := publicKey.(*ecdsa.PublicKey)
		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// hash the data
		dataHashBytes := sha256.Sum256([]byte(req.Data))
		dataHash := hex.EncodeToString(dataHashBytes[:])

		// send to my address
		toAddress := fromAddress

		gasPrice, err := client.SuggestGasPrice(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
		if err != nil {
			log.Fatal(err)
		}

		tx := types.NewTransaction(
			nonce,
			toAddress,
			big.NewInt(0),
			30000,
			gasPrice,
			common.FromHex("0x"+dataHash),
		)

		chainID, err := client.ChainID(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
		if err != nil {
			log.Fatal(err)
		}

		err = client.SendTransaction(context.Background(), signedTx)
		if err != nil {
			log.Fatal(err)
		}

		return c.JSON(fiber.Map{
			"tx_hash": signedTx.Hash().Hex(),
		})
	})

	// verify data on RON metamask service
	app.Post("/ron-verify", func(c *fiber.Ctx) error {
		type Request struct {
			TxHash string `json:"tx_hash"`
			Data   string `json:"data"`
		}

		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// connect to RON
		client, err := ethclient.Dial("https://saigon-testnet.roninchain.com/rpc")
		if err != nil {
			log.Fatal(err)
		}

		// convert tx hash
		txHash := common.HexToHash(req.TxHash)

		// get transaction by hash
		tx, _, err := client.TransactionByHash(context.Background(), txHash)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Transaction not found",
			})
		}

		// hash again the data
		dataHashBytes := sha256.Sum256([]byte(req.Data))
		dataHash := hex.EncodeToString(dataHashBytes[:])

		// compare the data
		txDataHex := hex.EncodeToString(tx.Data()[0:32]) // first 32 bytes

		isMatch := txDataHex == dataHash

		var msg string
		if isMatch {
			msg = "Data match"
		} else {
			msg = "Data does not match"
		}
		return c.JSON(fiber.Map{
			"match": isMatch,
			"message": msg,
		})
	})

	// connect with ethereum client
	app.Get("/eth-connect", func(c *fiber.Ctx) error {
		// connect via rpc url
		client, err := ethclient.Dial("https://rpc.ankr.com/eth_sepolia")

		return c.JSON(fiber.Map{
			"connected": err == nil,
			"client": client,
		})
	})

	// generate a new ethereum wallet
	app.Get("/eth-new-wallet", func(c *fiber.Ctx) error {
		// generate a new wallet
		privateKey, err := crypto.GenerateKey()

		privateKeyBytes := crypto.FromECDSA(privateKey)
		fmt.Printf("Private Key: %x\n", privateKeyBytes)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to generate wallet",
			})
		}

		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)

		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to get public key",
			})
		}

		address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()

		return c.JSON(fiber.Map{
			"address": address,
			"private_key": hex.EncodeToString(privateKeyBytes),
		})
	})

	// verify signature without sending tx
	app.Post("/eth-verify-signature", func(c *fiber.Ctx) error {
		type Request struct {
			Address   string `json:"address"`
			Signature string `json:"signature"`
			Message   string `json:"message"`
		}

		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		msgs := req.Message

		// hash the message cannot use this hash cause metamask didnt sign this way
		// msgHash := crypto.Keccak256Hash([]byte(req.Message))

		// use this way for hashing message
		msgHash := crypto.Keccak256Hash(
			[]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(msgs), msgs)),
		)

		// decode signature

		sigHex := req.Signature
		// remove 0x prefix if present
		if strings.HasPrefix(sigHex, "0x") {
			sigHex = sigHex[2:]
		}

		signatureBytes, err := hex.DecodeString(sigHex)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid signature format",
			})
		}
		

		// adjust V value
		if signatureBytes[64] >= 27 {
			signatureBytes[64] -= 27
		}

		// recover public key
		pubKey, err := crypto.SigToPub(msgHash.Bytes(), signatureBytes)
		if err != nil {
			fmt.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to recover public key",
			})
		}

		recoveredAddress := crypto.PubkeyToAddress(*pubKey).Hex()

		isMatch := strings.ToLower(recoveredAddress) == strings.ToLower(req.Address)

		var msg string
		if isMatch {
			msg = "Signature is valid"
		} else {
			msg = "Signature is invalid"
		}
		return c.JSON(fiber.Map{
			"match": isMatch,
			"message": msg,
		})
	})

	log.Fatal(app.Listen(":8080"))
}