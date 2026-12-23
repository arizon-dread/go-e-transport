# go-e-transport

Det här är tänkt som en klientimplementering av Skatteverkets SHS-REST-brygga.  
Se [Skatteverkets dokumentation](https://www.skatteverket.se/foretag/etjansterochblanketter/allaetjanster/tjanster/etransport/eblexempel.4.18e1b10334ebe8bc80003755.html#Lamnainfilertilletransportmedautomatik) om hur man använder e-transport.

## Funktionalitet

Tanken är att man ska köra go-e-transport som en kontinuerligt körande process som monitorerar kataloger efter filer. När filer läggs i katalogerna skickar den iväg dem med e-transport till mottagarens adress baserat på configen.  
Det är svårt att garantera ur filmonitoreringssynpunkt att filerna som hamnar i de övervakade katalogerna är färdigskrivna, rekommendationen är därför att man skriver filerna till en tempkatalog utanför monitoreringen och sedan gör en rename till den rätta katalogen i outbox-mappen.

Lägg till ny config innan du skapar upp nya katalogflöden.

### Exempelkonfiguration

```yaml
recipients:
  - name: skatteverket
    url: https://shs.skatteverket.se
products:
  - name: type-1
    value: a4c8342e-fe20-11f1-b2ee-3b944bd8335a
    meta: "recipient=2021005448.PIR"
certs:
  client-certs:
    cert: ./certs/cert.crt
    key: ./certs/cert.key
  ca-trust: ./certs/ca-trust.crt
paths:
  inbox: ./inbox
  outbox: ./outbox
  sent: ./sent
  error: ./error
  temp: ./temp

```

Om du tar bort configen från disk försöker programmet skriva ner den till disk från minnet igen.

### Exempel mappstruktur

```
./
  go-e-transport //executable
  certs/
    cert.crt
    cert.key
    ca-trust.crt
  conf/
    config.yaml
  inbox/
    skatteverket/
      produkttyp/
        txid/
          <filer>
  outbox/
    skatteverket/
      type-1/
        txid/
          <filer>
  sent/
    skatteverket/
      type-1/
        txid/
          <filer>
  error/
    skatteverket/
      type-1/
        txid/
          <filer>
  temp/
    skatteverket/
      type-1/
        txid/
          <filer>
```

### Ej implementerat

Hämtning av filer via inbox och config för det är inte implementerat vid skrivande stund, endast sändning.
