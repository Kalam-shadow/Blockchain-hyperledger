'use strict';

const express = require('express');
const cors = require('cors');
const { connect, hash, signers } = require('@hyperledger/fabric-gateway');
const grpc = require('@grpc/grpc-js');
const crypto = require('node:crypto');
const fs = require('node:fs/promises');
const path = require('node:path');

// --- Constants ---
const app = express();
const PORT = 8080;
const HOST = '0.0.0.0';

const CHANNEL_NAME = 'rewards-channel';
const CONTRACT_NAME = 'carauction'; // <-- *** CHANGED ***
const MSP_ID = 'Org1MSP';

// --- Paths (Based on test-network structure) ---
const cryptoPath = path.resolve(
    __dirname,
    '..',
    'test-network',
    'organizations',
    'peerOrganizations',
    'org1.example.com'
);

const keyDirectoryPath = path.resolve(
    cryptoPath,
    'users',
    'User1@org1.example.com',
    'msp',
    'keystore'
);

const certDirectoryPath = path.resolve(
    cryptoPath,
    'users',
    'User1@org1.example.com',
    'msp',
    'signcerts'
);

const tlsCertPath = path.resolve(
    cryptoPath,
    'peers',
    'peer0.org1.example.com',
    'tls',
    'ca.crt'
);

const PEER_ENDPOINT = 'localhost:7051';
const PEER_HOST_ALIAS = 'peer0.org1.example.com';

// --- Middleware ---
app.use(cors());
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// --- Helper Functions (Same as before) ---

async function newGrpcConnection() {
    const tlsRootCert = await fs.readFile(tlsCertPath);
    const tlsCredentials = grpc.credentials.createSsl(tlsRootCert);
    return new grpc.Client(PEER_ENDPOINT, tlsCredentials, {
        'grpc.ssl_target_name_override': PEER_HOST_ALIAS,
    });
}

async function getFirstDirFileName(dirPath) {
    const files = await fs.readdir(dirPath);
    const file = files[0];
    if (!file) {
        throw new Error(`No files in directory: ${dirPath}`);
    }
    return path.join(dirPath, file);
}

async function newIdentity() {
    const certPath = await getFirstDirFileName(certDirectoryPath);
    const credentials = await fs.readFile(certPath);
    return { mspId: MSP_ID, credentials };
}

async function newSigner() {
    const keyPath = await getFirstDirFileName(keyDirectoryPath);
    const privateKeyPem = await fs.readFile(keyPath);
    const privateKey = crypto.createPrivateKey(privateKeyPem);
    return signers.newPrivateKeySigner(privateKey);
}

// --- Main Connection Function ---
async function connectToNetwork() {
    const client = await newGrpcConnection();

    const gateway = connect({
        client,
        identity: await newIdentity(),
        signer: await newSigner(),
        hash: hash.sha256,
        evaluateOptions: () => ({ deadline: Date.now() + 5000 }),
        endorseOptions: () => ({ deadline: Date.now() + 15000 }),
        submitOptions: () => ({ deadline: Date.now() + 5000 }),
        commitStatusOptions: () => ({ deadline: Date.now() + 60000 }),
    });

    const network = gateway.getNetwork(CHANNEL_NAME);
    const contract = network.getContract(CONTRACT_NAME);

    return { gateway, contract, client };
}

// --- API Routes ---

app.get('/', (req, res) => {
    res.sendFile(path.join(__dirname, 'index.html'));
});

// POST: Create a new vehicle
app.post('/vehicles', async (req, res) => {
    console.log('Request to /vehicles:', req.body);
    const { vin, make, model, color, owner } = req.body;
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        await contract.submitTransaction('CreateVehicle', vin, make, model, color, owner);
        res.json({ message: `Vehicle ${vin} created successfully` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// GET: Query a vehicle
app.get('/vehicles/:vin', async (req, res) => {
    console.log('Request to /vehicles:', req.params.vin);
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        const result = await contract.evaluateTransaction('QueryVehicle', req.params.vin);
        res.json(JSON.parse(result.toString()));
    } catch (error) {
        console.error(error);
        if(error.message.includes('does not exist')) {
            return res.status(404).json({ error: error.message });
        }
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// POST: Create a new auction
app.post('/auctions', async (req, res) => {
    console.log('Request to /auctions:', req.body);
    const { auctionID, vin, reservePrice } = req.body;
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        await contract.submitTransaction('CreateAuction', auctionID, vin, reservePrice);
        res.json({ message: `Auction ${auctionID} created successfully` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// GET: Query an auction
app.get('/auctions/:id', async (req, res) => {
    console.log('Request to /auctions:', req.params.id);
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        const result = await contract.evaluateTransaction('QueryAuction', req.params.id);
        res.json(JSON.parse(result.toString()));
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// POST: Make a bid
app.post('/bids', async (req, res) => {
    console.log('Request to /bids:', req.body);
    const { auctionID, bidAmount, bidderID } = req.body;
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        await contract.submitTransaction('MakeBid', auctionID, bidAmount, bidderID);
        res.json({ message: `Bid of ${bidAmount} placed for ${bidderID}` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// POST: Close an auction
app.post('/auctions/close', async (req, res) => {
    console.log('Request to /auctions/close:', req.body);
    const { auctionID } = req.body;
    let gateway, client, contract;
    try {
        ({ gateway, contract, client } = await connectToNetwork());
        await contract.submitTransaction('CloseAuction', auctionID);
        res.json({ message: `Auction ${auctionID} closed` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// --- Start Server ---
app.listen(PORT, HOST, () => {
    console.log(`Car Auction API server running on http://${HOST}:${PORT}`);
});
