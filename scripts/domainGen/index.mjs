import * as fs from "fs";
import { genEndpointTemplate } from "./templates/endpoint.template.mjs";
import { genModelTemplate } from "./templates/model.template.mjs";
import { genReadmeTemplate } from "./templates/readme.template.mjs";
import { genServiceTemplate } from "./templates/service.template.mjs";
import { genTransportHTTPTemplate } from "./templates/transport.http.template.mjs";

function createDomainFiles() {
    const domainName = process.argv[2];
    const isPublic = process.argv[3] === "true";
    const goModFile = fs.readFileSync("./go.mod", "utf-8");
    const moduleLine = goModFile.split("\n").find(line => line.startsWith("module"));
    const projectModule = moduleLine.replace("module", "").trim();

    console.log("[gen/crud]","module", projectModule);
    console.log("[gen/crud]","Creating domain files for", domainName);

    if (!domainName) {
        console.error("[gen/crud]","ERROR:","Please provide a domain name.");
        process.exit(1);
    }

    const sanitizedDomainName = domainName.replace(/[^a-zA-Z0-9_]/g, "_");
    const domainDir = `./pkg/domains/${sanitizedDomainName}`;

    // Check if the directory already exists
    if (fs.existsSync(domainDir)) {
        console.error("[gen/crud]","ERROR:",`Domain "${domainName}" already exists.`);
        process.exit(1);
    }

    // Create the directory
    fs.mkdirSync(domainDir, { recursive: true });
    fs.mkdirSync(`${domainDir}/transport`, { recursive: true });

    // Generate and write the files
    fs.writeFileSync(`${domainDir}/endpoint.go`, genEndpointTemplate(sanitizedDomainName, projectModule, isPublic));
    fs.writeFileSync(`${domainDir}/model.go`, genModelTemplate(sanitizedDomainName));
    fs.writeFileSync(`${domainDir}/service.go`, genServiceTemplate(sanitizedDomainName));
    fs.writeFileSync(`${domainDir}/transport/http.go`, genTransportHTTPTemplate(sanitizedDomainName, projectModule));
    fs.writeFileSync(`${domainDir}/README.md`, genReadmeTemplate(sanitizedDomainName, projectModule, isPublic));

    console.log("[gen/crud]",`Domain "${domainName}" created successfully.`);
    console.log("[gen/crud]",`Files generated:`);
    console.log("[gen/crud]",`  - ${domainDir}/model.go`);
    console.log("[gen/crud]",`  - ${domainDir}/service.go`);
    console.log("[gen/crud]",`  - ${domainDir}/endpoint.go`);
    console.log("[gen/crud]",`  - ${domainDir}/transport/http.go`);
    console.log("[gen/crud]",`  - ${domainDir}/README.md`);
}
createDomainFiles();

// usage:
// node scripts/domainGen/index.mjs <domainName> <isPublic>