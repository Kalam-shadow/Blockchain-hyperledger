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
const CONTRACT_NAME = 'fitcoin';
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

// --- Helper Functions (from app.js) ---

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

// GET: Query a member's wallet
app.get('/wallet/:id', async (req, res) => {
    console.log('Request to /wallet:', req.params.id);
    const memberID = req.params.id;
    // *** THE FIX IS HERE ***
    let gateway, client, contract; 

    try {
        ({ gateway, contract, client } = await connectToNetwork());
        console.log(`Evaluating transaction: QueryWallet(${memberID})`);
        const result = await contract.evaluateTransaction('QueryWallet', memberID);
        console.log(`Transaction result: ${result.toString()}`);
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

// POST: Create a new member
app.post('/members', async (req, res) => {
    console.log('Request to /members:', req.body);
    const { memberID, name } = req.body;
    if (!memberID || !name) {
        return res.status(400).json({ error: 'memberID and name are required' });
    }
    // *** THE FIX IS HERE ***
    let gateway, client, contract;

    try {
        ({ gateway, contract, client } = await connectToNetwork());
        console.log(`Submitting transaction: CreateMember(${memberID}, ${name})`);
        await contract.submitTransaction('CreateMember', memberID, name);
        console.log('Transaction has been submitted');
        res.json({ message: `Member ${memberID} created successfully` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// POST: Award points
app.post('/award', async (req, res) => {
    console.log('Request to /award:', req.body);
    const { memberID, points } = req.body;
    if (!memberID || !points) {
        return res.status(400).json({ error: 'memberID and points are required' });
    }
    // *** THE FIX IS HERE ***
    let gateway, client, contract;

    try {
        ({ gateway, contract, client } = await connectToNetwork());
        console.log(`Submitting transaction: AwardPoints(${memberID}, ${points})`);
        await contract.submitTransaction('AwardPoints', memberID, points);
        console.log('Transaction has been submitted');
        res.json({ message: `Awarded ${points} points to ${memberID}` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// POST: Redeem points
app.post('/redeem', async (req, res) => {
    console.log('Request to /redeem:', req.body);
    const { memberID, points } = req.body;
    if (!memberID || !points) {
        return res.status(400).json({ error: 'memberID and points are required' });
    }
    // *** THE FIX IS HERE ***
    let gateway, client, contract;

    try {
        ({ gateway, contract, client } = await connectToNetwork());
        console.log(`Submitting transaction: RedeemPoints(${memberID}, ${points})`);
        await contract.submitTransaction('RedeemPoints', memberID, points);
        console.log('Transaction has been submitted');
        res.json({ message: `Redeemed ${points} points from ${memberID}` });
    } catch (error) {
        console.error(error);
        res.status(500).json({ error: error.message });
    } finally {
        gateway?.close();
        client?.close();
    }
});

// GET: Query transaction history
app.get('/history/:id', async (req, res) => {
    console.log('Request to /history:', req.params.id);
    const memberID = req.params.id;
    // *** THE FIX IS HERE ***
    let gateway, client, contract;

    try {
        ({ gateway, contract, client } = await connectToNetwork());
        console.log(`Evaluating transaction: QueryHistory(${memberID})`);
        const result = await contract.evaluateTransaction('QueryHistory', memberID);
        console.log(`Transaction result: ${result.toString()}`);
        res.json(JSON.parse(result.toString()));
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
    console.log(`FitCoin API server running on http://${HOST}:${PORT}`);
});
