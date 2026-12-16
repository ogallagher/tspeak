currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/first.ts] *new* 
exporta const a = 1;
//// [/home/src/workspaces/project/tsconfig.json] *new* 
{ "compilerOptions": { "sourceDialect": "ts-spa" } }

tsc -p . --showConfig
ExitStatus:: Success
Output::
{
    "compilerOptions": {
        "sourceDialect": "js-spa"
    },
    "files": [
        "./first.ts"
    ]
}
