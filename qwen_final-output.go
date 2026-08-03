package main

import (
        "encoding/json"
        "fmt"
        "os"
        "strings"
)

func printUsage() {
        fmt.Fprintln(os.Stderr, "Usage: sort-json <file>")
        fmt.Fprintf(os.Stderr, "\nFlags:\n")
        fmt.Fprint(os.Stderr, "-h or --help    Show this help message\n")
}

type node interface{} 

// recursively sorts maps and returns them. arrays are returned as-is      

func recurseSort(v interface{}) (interface{}, error) {
        switch n := v.(type){
        case map[string]interface{}:
                keys := sortedKeyList(n) // Get key list from a map, sort it; return ordered keys array to re-assign in newMap.
    sortedKeys := make(map[string]any); for _, k := range sorted {sorted = append(sorted,k)}

        sort.Slice(keys, func(i,j int) bool {return strings.Compare(fmt.Spr

strings.Compare(fmt.Sprintf("%s",keys[i]),fmt.Sprintf("%s",keys[j])<0}strings.Compare(fmt.Sprint("%s",keys[i]),fmt.Sprintf("%s",keys[j])<0} } // sort keys lexicographically.
        newMap:=make(map[string]interface{}); for i := range keys
{newMap[keys[i]]=n[keys[i]];} return newMap, nil

        case []interface{}: 
                result:=make([]any,len(n));for,i,v:=range n{if sorted,value

sorted,value,_:=recurseSort(v){result[i]=value}; else{returnnil}};
return result,nil
    }return v,nil} // pass through if not object or array. 

func main(){

   args := os.Args[1:] 
   helpFlag = len(args) > 0 && (args[0] == "-h" || args[0] 
=="--help");
        if hasHelp() { printUsage(); return; } // exit with 0 on success   
if --help flag used.

        if len(args) != 1{ fmt.Fprintln(os.Stderr,"Error: no file path prov

provided\n",printUsage()); os.Exit(1); } 

        filePath := args[0]
        data, err:=os.ReadFile(filePath) 
        if err!=nil {fmt.Fprintf(os.Stderr,"error reading input:%v\n",err);

return} // exit with 1 if arg missing.

        var root interface{}; err = json.Unmarshal(data,&root) 
   if err != nil{ fmt.Fprintf(os.Stderr,"%s: error parsing JSON - 
%v\n","Invalid Input:",err); os.Exit(2);} 

    sorted,err := recurseSort(root)// call recursive sort function
with parsed input
        if err!=nil {fmt.Fprintln(os.Stderr, "Error sorting keys: ",err)}

        var formatted []byte; if out,err :=json.MarshalIndent(sorted,"", " 

"); err != nil{ fmt.Fprintf(os.Stderr,"%s\n","error serializing to
JSON:", err); os.Exit(2);} 
        fmt.Println(string(out)) 

}
