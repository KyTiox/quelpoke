for i in $(seq 12); do
  if curl -fsS -m 5 "$1" | grep -q "$2"; then
    echo "OK: $1 sert la version $2"
    exit 0
  fi
  echo "essai $i/12 rate"
  sleep 5
done
echo "ECHEC: $1 ne sert pas la version $2"
exit 1
